package app

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"Q-Solver/pkg/answersummary"
	"Q-Solver/pkg/config"
	"Q-Solver/pkg/llm"
	"Q-Solver/pkg/questionbank"
	"Q-Solver/pkg/solution"
)

type persistenceFailureProvider struct {
	store *questionbank.Store
	err   error
}

func (p *persistenceFailureProvider) GenerateContentStream(_ context.Context, _ []llm.Message, onChunk llm.StreamCallback) (llm.Message, error) {
	if onChunk != nil {
		onChunk(llm.StreamChunk{Type: llm.ChunkContent, Content: "answer"})
	}
	session, _ := p.store.Snapshot()
	manifest := filepath.Join(p.store.Root(), "_记录", session.ID, "session.json")
	backup := manifest + ".bak"
	if p.err = os.Rename(manifest, backup); p.err == nil {
		p.err = os.Mkdir(manifest, 0700)
	}
	return llm.NewAssistantMessage("answer"), nil
}

func (p *persistenceFailureProvider) GenerateContent(context.Context, string, []llm.Message) (llm.Message, error) {
	return llm.Message{}, nil
}
func (p *persistenceFailureProvider) GetModels(context.Context) ([]string, error) { return nil, nil }
func (p *persistenceFailureProvider) TestChat(context.Context) error              { return nil }

type numberingCaptureProvider struct {
	store    *questionbank.Store
	calls    int
	messages []llm.Message
	answer   string
	t        *testing.T
}

func (p *numberingCaptureProvider) GenerateContentStream(_ context.Context, messages []llm.Message, _ llm.StreamCallback) (llm.Message, error) {
	p.calls++
	p.messages = messages
	if p.store != nil {
		session, _ := p.store.Snapshot()
		if len(session.Records) != 2 || session.Records[1].Status != questionbank.Running {
			p.t.Fatalf("模型调用前必须已创建当前 running Record: %+v", session.Records)
		}
	}
	return llm.NewAssistantMessage(p.answer), nil
}

func (p *numberingCaptureProvider) GenerateContent(context.Context, string, []llm.Message) (llm.Message, error) {
	return llm.Message{}, nil
}
func (p *numberingCaptureProvider) GetModels(context.Context) ([]string, error) { return nil, nil }
func (p *numberingCaptureProvider) TestChat(context.Context) error              { return nil }

func configuredSolveManager(t *testing.T) *config.ConfigManager {
	t.Helper()
	isolateUserConfigDirs(t)
	manager := config.NewConfigManager()
	if err := manager.Load(); err != nil {
		t.Fatal(err)
	}
	if err := manager.Patch(func(cfg *config.Config) {
		cfg.APIKey = "test-key"
		cfg.Model = "test-model"
		cfg.DomainId = "general-assistant"
		cfg.KeepContext = false
		cfg.OutputMode = "desktop"
	}); err != nil {
		t.Fatal(err)
	}
	return manager
}

type modeCaptureProvider struct {
	messages [][]llm.Message
}

func (p *modeCaptureProvider) GenerateContentStream(_ context.Context, messages []llm.Message, _ llm.StreamCallback) (llm.Message, error) {
	p.messages = append(p.messages, messages)
	return llm.NewAssistantMessage("A"), nil
}

func (p *modeCaptureProvider) GenerateContent(context.Context, string, []llm.Message) (llm.Message, error) {
	return llm.Message{}, nil
}
func (p *modeCaptureProvider) GetModels(context.Context) ([]string, error) { return nil, nil }
func (p *modeCaptureProvider) TestChat(context.Context) error              { return nil }

func TestSolveModeFastUsesGenSpeedWithoutChangingConfig(t *testing.T) {
	manager := configuredSolveManager(t)
	if err := manager.Patch(func(c *config.Config) {
		c.DomainId = "gen-step"
		c.KeepContext = true
	}); err != nil {
		t.Fatal(err)
	}
	provider := &modeCaptureProvider{}
	app := &App{configManager: manager, solver: solution.NewSolver(provider), solveAttempts: newSolveAttemptTracker()}
	before := manager.Get()
	req := solveRunRequest{screenshots: []string{"image"}, mode: SolveModeFast, normalDomainID: before.DomainId, keepContext: before.KeepContext}
	if !app.solveInternal(context.Background(), 1, req, 0, 0) {
		t.Fatal("fast solve failed")
	}
	system := provider.messages[0][0].Content
	if !strings.Contains(system, "Speed Solver") || strings.Contains(system, "Step-by-Step Tutor") {
		t.Fatalf("fast prompt=%q", system)
	}
	after := manager.Get()
	if !reflect.DeepEqual(before, after) {
		t.Fatal("fast solve mutated persisted config")
	}
}

func TestSolveModeNormalUsesSelectedDomain(t *testing.T) {
	manager := configuredSolveManager(t)
	if err := manager.Patch(func(c *config.Config) { c.DomainId = "gen-step" }); err != nil {
		t.Fatal(err)
	}
	provider := &modeCaptureProvider{}
	app := &App{configManager: manager, solver: solution.NewSolver(provider), solveAttempts: newSolveAttemptTracker()}
	req := solveRunRequest{screenshots: []string{"image"}, mode: SolveModeNormal, normalDomainID: "gen-step"}
	if !app.solveInternal(context.Background(), 2, req, 0, 0) {
		t.Fatal("normal solve failed")
	}
	if !strings.Contains(provider.messages[0][0].Content, "Step-by-Step Tutor") {
		t.Fatal("selected domain missing")
	}
}

func TestSolveCreatesRecordBeforeReadingNumberingContext(t *testing.T) {
	a, store, image := archiveApp(t)
	previousID, err := store.BeginWithContext([]string{image}, "test-model", "general-assistant", false)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.FinishWithConversationResult(previousID, "previous", []answersummary.Item{{
		Label: "7", Kind: answersummary.KindSingleChoice, Value: "A", Status: answersummary.StatusReady,
	}}, questionbank.Completed, &questionbank.ConversationSnapshot{
		Version: 1, Quality: questionbank.ConversationQualityPersisted,
	}); err != nil {
		t.Fatal(err)
	}

	a.configManager = configuredSolveManager(t)
	answer := "解答\n\n## 最终答案汇总\n| 题号 | 题型 | 可填写答案 |\n|---|---|---|\n| 8 | 单选 | B |"
	provider := &numberingCaptureProvider{store: store, answer: answer, t: t}
	a.solver = solution.NewSolver(provider)

	cfg := a.configManager.Get()
	run := solveRunRequest{screenshots: []string{image}, mode: SolveModeNormal, normalDomainID: cfg.DomainId, keepContext: cfg.KeepContext}
	if ok := a.solveInternal(context.Background(), 2, run, 0, 0); !ok {
		t.Fatal("有效回答应解题成功")
	}
	if provider.calls != 1 {
		t.Fatalf("不得新增模型调用: %d", provider.calls)
	}
	currentUser := provider.messages[len(provider.messages)-1]
	if len(currentUser.Parts) != 2 || currentUser.Parts[0].Type != llm.ContentText ||
		!strings.Contains(currentUser.Parts[0].Text, "7") || !strings.Contains(currentUser.Parts[0].Text, "8") ||
		currentUser.Parts[1].Type != llm.ContentImage || currentUser.Parts[1].Base64 != image {
		t.Fatalf("编号摘要未在当前 Record 创建后注入 user multipart: %+v", currentUser.Parts)
	}
	session, dirty := store.Snapshot()
	if dirty || len(session.Records) != 2 || len(session.Records[1].AnswerItems) != 1 || session.Records[1].AnswerItems[0].Value != "B" {
		t.Fatalf("结构化终态未原子保存: session=%+v dirty=%v", session, dirty)
	}
}

func TestSolveWithoutQuestionBankUsesEmptyNumberingContext(t *testing.T) {
	manager := configuredSolveManager(t)
	answer := "解答\n\n## 最终答案汇总\n| 题号 | 题型 | 可填写答案 |\n|---|---|---|\n| 1 | 单选 | C |"
	provider := &numberingCaptureProvider{answer: answer, t: t}
	a := &App{configManager: manager, solver: solution.NewSolver(provider)}

	cfg := manager.Get()
	run := solveRunRequest{screenshots: []string{"synthetic-image"}, mode: SolveModeNormal, normalDomainID: cfg.DomainId, keepContext: cfg.KeepContext}
	if ok := a.solveInternal(context.Background(), 3, run, 0, 0); !ok {
		t.Fatal("无题库时仍应解题成功")
	}
	currentUser := provider.messages[len(provider.messages)-1]
	if len(currentUser.Parts) != 1 || currentUser.Parts[0].Type != llm.ContentImage {
		t.Fatalf("无 Store/capture 时编号上下文必须为空: %+v", currentUser.Parts)
	}
}

func TestSolveRollsBackConversationWhenQuestionBankCompletionCannotPersist(t *testing.T) {
	isolateUserConfigDirs(t)
	a, store, image := archiveApp(t)
	manager := config.NewConfigManager()
	if err := manager.Load(); err != nil {
		t.Fatal(err)
	}
	if err := manager.Patch(func(cfg *config.Config) {
		cfg.APIKey = "test-key"
		cfg.Model = "test-model"
		cfg.DomainId = "general-assistant"
		cfg.KeepContext = true
		cfg.OutputMode = "desktop"
	}); err != nil {
		t.Fatal(err)
	}
	a.configManager = manager
	provider := &persistenceFailureProvider{store: store}
	a.solver = solution.NewSolver(provider)

	cfg := manager.Get()
	run := solveRunRequest{screenshots: []string{image}, mode: SolveModeNormal, normalDomainID: cfg.DomainId, keepContext: cfg.KeepContext}
	if ok := a.solveInternal(context.Background(), 1, run, 0, 0); ok {
		t.Fatal("题库完成记录保存失败时不应报告整轮成功")
	}
	if provider.err != nil {
		t.Fatalf("注入题库持久化失败点失败: %v", provider.err)
	}
	if got := a.solver.SnapshotConversation(); len(got.Turns) != 0 {
		t.Fatalf("题库持久化失败后 Solver 保留了未归档轮次: %+v", got)
	}
	if len(a.conversationRefs) != 0 {
		t.Fatalf("题库持久化失败后 App 引用账本被推进: %+v", a.conversationRefs)
	}
	session, dirty := store.Snapshot()
	if !dirty {
		t.Fatal("题库持久化失败后应保持未保存阻断状态")
	}
	if session.Conversation != nil {
		t.Fatalf("失败保存不应把新对话快照伪装成已提交: %+v", session.Conversation)
	}
	if len(session.Records) != 1 || session.Records[0].Status != questionbank.Running {
		t.Fatalf("失败保存后应保留原内存记录供故障处理: %+v", session.Records)
	}
	if !store.HasPendingCompletion() {
		t.Fatal("失败保存后未保留可重试完成态")
	}

	manifest := filepath.Join(store.Root(), "_记录", session.ID, "session.json")
	if err := os.Remove(manifest); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(manifest+".bak", manifest); err != nil {
		t.Fatal(err)
	}
	if err := a.SaveQuestionBankSession(); err != nil {
		t.Fatalf("题库重试保存失败: %v", err)
	}

	recovered, dirty := store.Snapshot()
	if dirty || store.HasPendingCompletion() || recovered.Records[0].Status != questionbank.Completed || recovered.Conversation == nil {
		t.Fatalf("重试后题库完成态未恢复: session=%+v dirty=%v", recovered, dirty)
	}
	conversation := a.solver.SnapshotConversation()
	if len(conversation.Turns) != 1 || conversation.Turns[0].Assistant.Content != "answer" {
		t.Fatalf("重试后 Solver 上下文未同步恢复: %+v", conversation)
	}
	if len(a.conversationRefs) != 1 || a.conversationRefs[0].RecordID != recovered.Records[0].ID {
		t.Fatalf("重试后 App 引用账本未同步恢复: %+v", a.conversationRefs)
	}
}

func TestKeepContextOffClearsRefsAndStartupHistory(t *testing.T) {
	a, store, _, _ := nextExamApp(t)
	a.configManager = configuredSolveManager(t)
	a.llmService = llm.NewService(a.configManager.Get(), a.configManager)
	seedRetryableAttempt(a, a.conversationEpoch)
	a.onConfigChanged(config.Config{KeepContext: false}, config.Config{KeepContext: true})
	assertRetryInvalidated(t, a, 7)
	if len(a.conversationRefs) != 0 || len(a.solver.SnapshotConversation().Turns) != 0 {
		t.Fatal("OFF did not clear refs and solver")
	}
	a.onConfigChanged(config.Config{KeepContext: true}, config.Config{KeepContext: false})
	a.restoreCurrentQuestionBankConversation()
	if len(a.conversationRefs) != 0 || len(a.solver.SnapshotConversation().Turns) != 0 {
		t.Fatal("history resurrected on restore")
	}
	current, _ := store.Snapshot()
	snapshot, err := store.ConversationSnapshotByID(current.ID)
	if err != nil || len(snapshot.Turns) != 0 {
		t.Fatalf("persisted refs not cleared: %+v %v", snapshot, err)
	}
}

type contextSwitchProvider struct {
	app   *App
	calls int
}

func (p *contextSwitchProvider) GenerateContentStream(_ context.Context, _ []llm.Message, _ llm.StreamCallback) (llm.Message, error) {
	p.calls++
	p.app.onConfigChanged(config.Config{KeepContext: false}, config.Config{KeepContext: true})
	p.app.onConfigChanged(config.Config{KeepContext: true}, config.Config{KeepContext: false})
	return llm.NewAssistantMessage("completed while context was switched"), nil
}
func (p *contextSwitchProvider) GenerateContent(context.Context, string, []llm.Message) (llm.Message, error) {
	return llm.Message{}, nil
}
func (p *contextSwitchProvider) GetModels(context.Context) ([]string, error) { return nil, nil }
func (p *contextSwitchProvider) TestChat(context.Context) error              { return nil }
func TestKeepContextSwitchDuringSolveDoesNotResurrectRefs(t *testing.T) {
	a, store, image, _ := nextExamApp(t)
	a.configManager = configuredSolveManager(t)
	if err := a.configManager.Patch(func(c *config.Config) { c.KeepContext = true }); err != nil {
		t.Fatal(err)
	}
	a.llmService = llm.NewService(a.configManager.Get(), a.configManager)
	provider := &contextSwitchProvider{app: a}
	a.solver.SetProvider(provider)
	epoch := a.conversationEpoch
	cfg := a.configManager.Get()
	run := solveRunRequest{screenshots: []string{image}, mode: SolveModeNormal, normalDomainID: cfg.DomainId, keepContext: cfg.KeepContext}
	if !a.solveInternal(context.Background(), 99, run, 0, epoch) {
		t.Fatal("record should still complete")
	}
	if provider.calls != 1 || len(a.conversationRefs) != 0 || len(a.solver.SnapshotConversation().Turns) != 0 {
		t.Fatal("in-flight history resurrected")
	}
	current, _ := store.Snapshot()
	if current.Conversation == nil || len(current.Conversation.Turns) != 0 {
		t.Fatal("old refs persisted")
	}
}

type scriptedSequenceProvider struct {
	replies  []string
	received [][]llm.Message
}

func (p *scriptedSequenceProvider) GenerateContentStream(_ context.Context, messages []llm.Message, _ llm.StreamCallback) (llm.Message, error) {
	cp := make([]llm.Message, len(messages))
	copy(cp, messages)
	p.received = append(p.received, cp)
	idx := len(p.received) - 1
	reply := ""
	if idx < len(p.replies) {
		reply = p.replies[idx]
	}
	return llm.NewAssistantMessage(reply), nil
}
func (p *scriptedSequenceProvider) GenerateContent(context.Context, string, []llm.Message) (llm.Message, error) {
	return llm.Message{}, nil
}
func (p *scriptedSequenceProvider) GetModels(context.Context) ([]string, error) { return nil, nil }
func (p *scriptedSequenceProvider) TestChat(context.Context) error              { return nil }

func lastUserText(messages []llm.Message) string {
	last := messages[len(messages)-1]
	var parts []string
	for _, part := range last.Parts {
		if part.Type == llm.ContentText {
			parts = append(parts, part.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func TestSolveSegmentQuestionTypeMemorySupersedesAndIsolatesAcrossSegments(t *testing.T) {
	a, store, image := archiveApp(t)
	a.configManager = configuredSolveManager(t)
	provider := &scriptedSequenceProvider{
		replies: []string{
			// Seg A, Round 1: pure question-type instruction screenshot
			"> **当前分段题型**：英语口语问答\n> **作答要求**：四六级自然口语，中英双语分段输出。\n\n已记住本分段当前题型。",
			// Seg A, Round 2: concrete speaking question (no new type header)
			"**EN:** I prefer focusing without music.\n**ZH:** 我更喜欢不听音乐专心学习。\n\n## 最终答案汇总\n| 题号 | 题型 | 可填写答案 |\n|---|---|---|\n| 1 | 简答 | I prefer focusing without music. |",
			// Seg A, Round 3: new question-type screenshot supersedes old type
			"> **当前分段题型**：不定项选择题\n> **作答要求**：逐项判断，可能有多个正确选项。\n\n已切换本分段题型。",
			// Seg A, Round 4: follow-up under new type
			"逐项分析完成。\n\n## 最终答案汇总\n| 题号 | 题型 | 可填写答案 |\n|---|---|---|\n| 2 | 多选 | AC |",
			// Seg B, Round 1 (after SplitQuestionBankSegment): must NOT inherit Seg A type
			"普通中文题目。\n\n## 最终答案汇总\n| 题号 | 题型 | 可填写答案 |\n|---|---|---|\n| 1 | 单选 | B |",
			// Seg A resumed via ContinueQuestionBankSession: restores Seg A's latest type ("不定项选择题")
			"继续分段 A 作答。\n\n## 最终答案汇总\n| 题号 | 题型 | 可填写答案 |\n|---|---|---|\n| 3 | 多选 | BD |",
		},
	}
	a.solver = solution.NewSolver(provider)
	cfg := a.configManager.Get()
	run := func(taskID int64) {
		t.Helper()
		req := solveRunRequest{screenshots: []string{image}, mode: SolveModeNormal, normalDomainID: cfg.DomainId, keepContext: false}
		if !a.solveInternal(context.Background(), taskID, req, 0, a.conversationEpoch) {
			t.Fatalf("round %d solve failed", taskID)
		}
	}

	// Round 1 (Seg A): no prior question type
	run(1)
	if text := lastUserText(provider.received[0]); strings.Contains(text, "【当前分段题型上下文】") {
		t.Fatalf("首轮不应携带旧题型上下文: %q", text)
	}

	// Round 2 (Seg A): inherits "英语口语问答" even with KeepContext=false
	run(2)
	if text := lastUserText(provider.received[1]); !strings.Contains(text, "当前题型：英语口语问答") {
		t.Fatalf("第 2 轮应注入分段题型英语口语问答，实际: %q", text)
	}
	if strings.Contains(provider.received[1][0].Content, "当前题型：英语口语问答") || strings.Contains(provider.received[1][0].Content, "四六级自然口语，中英双语分段输出。") {
		t.Fatal("分段题型上下文不得写入 system prompt")
	}

	// Round 3 (Seg A): still receives "英语口语问答" before switching to "不定项选择题"
	run(3)
	if text := lastUserText(provider.received[2]); !strings.Contains(text, "当前题型：英语口语问答") {
		t.Fatalf("第 3 轮请求前应仍携带旧题型英语口语问答，实际: %q", text)
	}

	// Round 4 (Seg A): superseded by "不定项选择题"
	run(4)
	if text := lastUserText(provider.received[3]); !strings.Contains(text, "当前题型：不定项选择题") || strings.Contains(text, "英语口语问答") {
		t.Fatalf("第 4 轮应已切换为不定项选择题且不再携带旧题型，实际: %q", text)
	}

	segA, _ := store.Snapshot()
	if segA == nil {
		t.Fatal("Segment A 应存在")
	}

	// End Segment A -> Segment B must start clean with zero question-type leakage
	if err := a.SplitQuestionBankSegment(); err != nil {
		t.Fatalf("SplitQuestionBankSegment failed: %v", err)
	}
	run(5)
	if text := lastUserText(provider.received[4]); strings.Contains(text, "【当前分段题型上下文】") || strings.Contains(text, "不定项选择题") {
		t.Fatalf("结束分段后的新分段 B 不得继承分段 A 的题型上下文，实际: %q", text)
	}

	// Continue Segment A -> restores Segment A's latest type ("不定项选择题")
	if _, err := a.ContinueQuestionBankSession(segA.ID); err != nil {
		t.Fatalf("ContinueQuestionBankSession failed: %v", err)
	}
	run(6)
	if text := lastUserText(provider.received[5]); !strings.Contains(text, "当前题型：不定项选择题") {
		t.Fatalf("续接回分段 A 后应恢复不定项选择题，实际: %q", text)
	}
}

func TestSolveWithoutQuestionBankRemembersFallbackQuestionTypeWithinEpoch(t *testing.T) {
	manager := configuredSolveManager(t)
	provider := &scriptedSequenceProvider{
		replies: []string{
			"> **当前分段题型**：英语口语问答\n> **作答要求**：四六级自然双语。\n\n已记住。",
			"**EN:** Quiet rooms help me focus.\n**ZH:** 安静的房间帮我集中注意力。",
		},
	}
	a := &App{configManager: manager, solver: solution.NewSolver(provider)}
	cfg := manager.Get()
	req := solveRunRequest{screenshots: []string{"synthetic-image"}, mode: SolveModeNormal, normalDomainID: cfg.DomainId, keepContext: false}

	if !a.solveInternal(context.Background(), 1, req, 0, a.conversationEpoch) {
		t.Fatal("无题库第 1 轮应成功")
	}
	if !a.solveInternal(context.Background(), 2, req, 0, a.conversationEpoch) {
		t.Fatal("无题库第 2 轮应成功")
	}
	if text := lastUserText(provider.received[1]); !strings.Contains(text, "当前题型：英语口语问答") {
		t.Fatalf("无题库降级模式下同 epoch 第 2 轮应继承题型，实际: %q", text)
	}
}
