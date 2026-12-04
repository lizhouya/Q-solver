package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"Q-Solver/pkg/answersummary"
	"Q-Solver/pkg/config"
	"Q-Solver/pkg/llm"
	"Q-Solver/pkg/questionbank"
	"Q-Solver/pkg/task"
)

func archiveApp(t *testing.T) (*App, *questionbank.Store, string) {
	t.Helper()
	store, err := questionbank.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = store.SetDefaultCompany("单位"); err != nil {
		t.Fatal(err)
	}
	var imageBytes bytes.Buffer
	if err = png.Encode(&imageBytes, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	imageURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(imageBytes.Bytes())
	a := &App{questionBank: &questionBankService{store: store}, taskManager: task.NewTaskCoordinator()}
	return a, store, imageURL
}
func TestQuestionBankCapturePrecedesOutputRouting(t *testing.T) {
	for _, mode := range []string{"desktop", "mobile", "dual"} {
		t.Run(mode, func(t *testing.T) {
			a, store, img := archiveApp(t)
			emit, finish := a.captureQuestion(context.Background(), config.Config{Model: "test", DomainId: "gen-solver", OutputMode: mode}, []string{img, img, img}, func(event string, data ...interface{}) {
				if event == "solution" {
					snap, dirty := store.Snapshot()
					if dirty || snap.Records[0].Answer != "complete answer" {
						t.Fatal("routing happened before archival")
					}
					route := decideRoute(mode, true)
					if mode == "mobile" && route.needDesktop {
						t.Fatal("mobile route unexpectedly needs desktop")
					}
				}
			})
			emit("solution-stream-chunk", "partial")
			emit("solution", "complete answer")
			finish()
			s, dirty := store.Snapshot()
			if dirty || len(s.Records) != 1 || len(s.Records[0].Images) != 3 || s.Records[0].Answer != "complete answer" {
				t.Fatal("archive depends on desktop/mobile events")
			}
			if a.GetQuestionBankStatus().Busy {
				t.Fatal("capture still busy")
			}
		})
	}
}
func TestQuestionBankCancelledRecordCannotOverwriteNext(t *testing.T) {
	a, store, img := archiveApp(t)
	ctx, cancel := context.WithCancel(context.Background())
	emit, finish := a.captureQuestion(ctx, config.Config{}, []string{img}, a.EmitEvent)
	emit("solution-stream-chunk", "partial")
	cancel()
	emit("solution-error", "sensitive upstream error must not be saved")
	finish()
	next, done := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	emit("solution", "late old result")
	next("solution", "new result")
	done()
	s, _ := store.Snapshot()
	if s.Records[0].Status != questionbank.Cancelled || s.Records[0].Answer != "partial" || s.Records[1].Answer != "new result" {
		t.Fatal("record association lost")
	}
}
func TestQuestionBankShutdownPersistsActiveSession(t *testing.T) {
	a, store, img := archiveApp(t)
	emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	emit("solution-stream-chunk", "partial")
	finish()
	a.shutdownQuestionBank()
	s, dirty := store.Snapshot()
	if dirty || s.Records[0].Status != questionbank.Interrupted {
		t.Fatal("shutdown did not preserve interrupted record")
	}
}

func TestQuestionBankPreferencesIgnoreLegacyCompany(t *testing.T) {
	got := preferencesForUI(questionBankPreferencesFile{
		Version:      2,
		ArchiveDir:   filepath.Join("C:", "output"),
		Company:      "旧单位不应继续作为默认值",
		AutoOrganize: true,
	})
	if got.Company != "" || !got.AutoOrganize {
		t.Fatalf("长期题库偏好仍暴露旧单位: %+v", got)
	}
}

func TestNormalizeLegacyQuestionBankPreferences(t *testing.T) {
	root := filepath.Join("C:", "output")
	got := normalizeLegacyPreferences(questionBankPreferencesFile{Version: 1, Root: root})
	if got.Version != 2 || got.ArchiveDir != filepath.Join(root, "求职笔试", "题库") {
		t.Fatalf("v1 偏好迁移错误: %+v", got)
	}
	if len(got.LegacyRoots) != 1 || got.LegacyRoots[0] != filepath.Join(root, "求职笔试", "会话记录") {
		t.Fatalf("legacy 记录目录丢失: %+v", got.LegacyRoots)
	}

	archive := filepath.Join(root, "求职笔试", "题库")
	direct := normalizeLegacyPreferences(questionBankPreferencesFile{Version: 1, Root: archive})
	if direct.ArchiveDir != archive {
		t.Fatalf("已是题库目录时被重复追加: %+v", direct)
	}
}

func TestExportCurrentQuestionBankSegmentSealsAndExportsOnce(t *testing.T) {
	a, store, img := archiveApp(t)
	a.configManager = config.NewConfigManager()
	a.questionBank.preferences = QuestionBankPreferences{Version: 2, ArchiveDir: store.Root(), Company: "测试单位"}
	emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	emit("solution", "answer")
	finish()

	if err := a.ExportCurrentQuestionBankSegment(); err != nil {
		t.Fatal(err)
	}
	a.questionBank.workers.Wait()
	status := a.GetQuestionBankStatus()
	if status.Organizing || status.Session == nil || status.Session.State != questionbank.Exported {
		t.Fatalf("导出后状态错误: %+v", status)
	}
	if status.LastExport.Directory == "" || status.LastExport.Markdown != "" || filepath.Base(status.LastExport.RawMarkdown) != "原始记录.md" {
		t.Fatalf("关闭模型整理时应只导出原始记录: %+v", status.LastExport)
	}
	if err := a.ExportCurrentQuestionBankSegment(); err == nil {
		t.Fatal("重复点击导出了已经封存的当前段")
	}

	next, done := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	next("solution", "next")
	done()
	current, _ := store.Snapshot()
	if current.ID == status.Session.ID || current.State != questionbank.Active || len(current.Records) != 1 {
		t.Fatalf("导出后下一题未进入新段: %+v", current)
	}
}

func TestExportQuestionBankSessionAllowsExplicitReexport(t *testing.T) {
	a, store, img := archiveApp(t)
	a.configManager = config.NewConfigManager()
	a.questionBank.preferences = QuestionBankPreferences{Version: 2, ArchiveDir: store.Root(), Company: "测试单位"}
	emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	emit("solution", "answer")
	finish()

	if err := a.ExportCurrentQuestionBankSegment(); err != nil {
		t.Fatal(err)
	}
	a.questionBank.workers.Wait()
	first := a.GetQuestionBankStatus()
	if first.Session == nil || first.Session.State != questionbank.Exported || first.LastExport.Directory == "" {
		t.Fatalf("首次导出状态错误: %+v", first)
	}
	if err := a.ExportQuestionBankSession(first.Session.ID); err != nil {
		t.Fatalf("显式历史重导出不可达: %v", err)
	}
	a.questionBank.workers.Wait()
	second := a.GetQuestionBankStatus()
	if second.LastExport.Directory == "" || second.LastExport.Directory == first.LastExport.Directory {
		t.Fatalf("显式重导出未生成新版本: first=%+v second=%+v", first.LastExport, second.LastExport)
	}
	if err := a.ExportCurrentQuestionBankSegment(); err == nil {
		t.Fatal("普通一键按钮不应重复导出已导出段")
	}
}

func TestAsyncExportKeepsResultWhenStatePersistenceFails(t *testing.T) {
	a, store, img := archiveApp(t)
	a.configManager = config.NewConfigManager()
	a.questionBank.preferences = QuestionBankPreferences{Version: 2, ArchiveDir: store.Root(), Company: "测试单位"}
	emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	emit("solution", "answer")
	finish()
	targetID, err := store.SealCurrent()
	if err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(store.Root(), "_记录", targetID, "session.json")
	backup := manifest + ".bak"
	if err = os.Rename(manifest, backup); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(manifest, 0700); err != nil {
		t.Fatal(err)
	}

	a.questionBank.mu.Lock()
	preferences, cfg, configErr := a.questionBankExportConfigLocked()
	if configErr != nil {
		a.questionBank.mu.Unlock()
		t.Fatal(configErr)
	}
	a.startQuestionBankExportLocked(targetID, preferences, cfg, nil)
	a.questionBank.mu.Unlock()
	a.questionBank.workers.Wait()

	status := a.GetQuestionBankStatus()
	if status.LastExport.Directory == "" {
		t.Fatalf("文件已经生成时丢失了导出结果: %+v", status)
	}
	if _, err = os.Stat(status.LastExport.RawMarkdown); err != nil {
		t.Fatalf("报告的原始记录不存在: %v", err)
	}
	if !strings.Contains(status.Message, "状态保存失败") {
		t.Fatalf("未准确区分文件生成与状态保存失败: %q", status.Message)
	}
}

func TestQuestionBankExportDraftUsesLocalMetadataWithoutModel(t *testing.T) {
	a, store, img := archiveApp(t)
	a.configManager = config.NewConfigManager()
	a.questionBank.preferences = QuestionBankPreferences{Version: 2, ArchiveDir: store.Root(), AutoOrganize: true}
	emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	emit("solution", "answer")
	finish()

	draft, err := a.GetQuestionBankExportDraft("")
	if err != nil {
		t.Fatal(err)
	}
	if draft.SessionID == "" || draft.Count != 1 || draft.Directory != store.Root() || !draft.AutoOrganize {
		t.Fatalf("导出草稿错误: %+v", draft)
	}
	if draft.Company != "单位" || draft.Type != "综合笔试" || !strings.Contains(draft.Name, "单位_综合笔试") {
		t.Fatalf("本地建议名称错误: %+v", draft)
	}
}

func TestQuestionBankExportOperationTracksLifecycle(t *testing.T) {
	a, store, img := archiveApp(t)
	a.configManager = config.NewConfigManager()
	emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	emit("solution", "answer")
	finish()
	targetID, err := store.SealCurrent()
	if err != nil {
		t.Fatal(err)
	}

	a.questionBank.mu.Lock()
	a.startQuestionBankExportWithOptionsLocked(targetID, nil, questionbank.ExportOptions{RawOnly: true}, config.Config{})
	if !a.questionBank.organizing || a.questionBank.operation != "exporting" {
		a.questionBank.mu.Unlock()
		t.Fatalf("本地导出未暴露 exporting 状态: organizing=%v operation=%q", a.questionBank.organizing, a.questionBank.operation)
	}
	a.questionBank.mu.Unlock()
	a.questionBank.workers.Wait()

	status := a.GetQuestionBankStatus()
	if status.Organizing || status.Operation != "" {
		t.Fatalf("本地导出结束后状态未清理: %+v", status)
	}
}

func TestQuestionBankExportRequestUsesOneOffOptions(t *testing.T) {
	a, store, img := archiveApp(t)
	a.configManager = config.NewConfigManager()
	a.questionBank.preferences = QuestionBankPreferences{Version: 2, ArchiveDir: store.Root(), AutoOrganize: true}
	emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	emit("solution", "answer")
	finish()
	current, _ := store.Snapshot()
	destination := t.TempDir()
	resolvedDestination, err := filepath.EvalSymlinks(destination)
	if err != nil {
		t.Fatal(err)
	}

	err = a.ExportQuestionBankSegment(QuestionBankExportRequest{
		SessionID:    current.ID,
		Company:      "本次单位",
		Type:         "行测",
		Name:         "本次单位_行测",
		Directory:    destination,
		AutoOrganize: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	a.questionBank.workers.Wait()
	status := a.GetQuestionBankStatus()
	if filepath.Dir(status.LastExport.Directory) != resolvedDestination {
		t.Fatalf("本次目录未生效: %+v", status.LastExport)
	}
	if status.LastExport.Markdown != "" {
		t.Fatalf("显式关闭整理后仍生成组织稿: %+v", status.LastExport)
	}
	if !strings.Contains(filepath.Base(status.LastExport.Directory), "本次单位_行测") {
		t.Fatalf("本次名称未生效: %s", status.LastExport.Directory)
	}
}

func TestQuestionBankExportRequestValidationDoesNotSealCurrent(t *testing.T) {
	a, store, img := archiveApp(t)
	a.configManager = config.NewConfigManager()
	a.questionBank.preferences = QuestionBankPreferences{Version: 2, ArchiveDir: store.Root()}
	emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	emit("solution", "answer")
	finish()
	before, _ := store.Snapshot()

	err := a.ExportQuestionBankSegment(QuestionBankExportRequest{
		SessionID: before.ID,
		Type:      "综合笔试",
		Name:      "无效目录",
		Directory: "relative-output",
	})
	if err == nil {
		t.Fatal("相对导出目录未被拒绝")
	}
	after, _ := store.Snapshot()
	if after.ID != before.ID || after.State != questionbank.Active {
		t.Fatalf("无效请求提前封存了当前段: before=%+v after=%+v", before, after)
	}
}

func TestQuestionBankExportDraftUsesStableNumberWithoutCompany(t *testing.T) {
	a, store, img := archiveApp(t)
	a.configManager = config.NewConfigManager()
	if err := store.SetDefaultCompany(""); err != nil {
		t.Fatal(err)
	}
	a.questionBank.preferences = QuestionBankPreferences{Version: 2, ArchiveDir: store.Root()}
	emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	emit("solution", "first")
	finish()
	first, err := a.GetQuestionBankExportDraft("")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(first.Name, "_01_综合笔试") || first.Company != "" {
		t.Fatalf("首个无单位编号错误: %+v", first)
	}
	if first.NumberedPrefix == "" || first.Name != first.NumberedPrefix+"_综合笔试" {
		t.Fatalf("首个无单位草稿未返回稳定编号前缀: %+v", first)
	}
	if err = a.SplitQuestionBankSegment(); err != nil {
		t.Fatal(err)
	}
	emit, finish = a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	emit("solution", "second")
	finish()
	second, err := a.GetQuestionBankExportDraft("")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(second.Name, "_02_综合笔试") {
		t.Fatalf("第二个无单位编号错误: %+v", second)
	}
	if second.NumberedPrefix == "" || second.NumberedPrefix == first.NumberedPrefix || second.Name != second.NumberedPrefix+"_综合笔试" {
		t.Fatalf("第二个无单位草稿编号前缀错误: first=%+v second=%+v", first, second)
	}
	again, err := a.GetQuestionBankExportDraft(first.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Name != first.Name {
		t.Fatalf("同一分段默认名称不稳定: first=%q again=%q", first.Name, again.Name)
	}
}

func TestQuestionBankExportRequestDoesNotPersistOneOffDirectory(t *testing.T) {
	a, store, img := archiveApp(t)
	a.configManager = config.NewConfigManager()
	a.questionBank.preferences = QuestionBankPreferences{Version: 2, ArchiveDir: store.Root()}
	emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	emit("solution", "answer")
	finish()
	current, _ := store.Snapshot()
	destination := t.TempDir()

	if err := a.ExportQuestionBankSegment(QuestionBankExportRequest{
		SessionID: current.ID,
		Type:      "综合笔试",
		Name:      "一次性目录",
		Directory: destination,
	}); err != nil {
		t.Fatal(err)
	}
	a.questionBank.workers.Wait()
	preferences := a.GetQuestionBankPreferences()
	if preferences.ArchiveDir != store.Root() {
		t.Fatalf("本次目录污染了长期偏好: %+v", preferences)
	}
}

func TestQuestionBankMetadataSuggestionAggregationAndAutomaticName(t *testing.T) {
	records := []questionbank.Record{
		{MetadataSuggestion: &questionbank.SourceMetadataSuggestion{Company: "示例单位", Issuer: "测评机构", Type: "逻辑判断", ReviewNote: "标题可见"}},
		{MetadataSuggestion: &questionbank.SourceMetadataSuggestion{Company: "示例单位", Issuer: "另一机构", Type: "逻辑判断", ReviewNote: "仍需核对"}},
		{MetadataSuggestion: &questionbank.SourceMetadataSuggestion{Company: "其他单位", Issuer: "测评机构", Type: "数量关系"}},
	}
	suggestion, conflict := aggregateMetadataSuggestion(records)
	if suggestion == nil || suggestion.Company != "示例单位" || suggestion.Issuer != "测评机构" || suggestion.Type != "逻辑判断" || !conflict {
		t.Fatalf("候选聚合未按频次和首次出现稳定选择: suggestion=%+v conflict=%v", suggestion, conflict)
	}
	if got := automaticQuestionBankName("笔试_20261023_01", "示例单位", "测评机构", "逻辑判断"); got != "示例单位_测评机构_逻辑判断" {
		t.Fatalf("自动名称错误: %q", got)
	}
	if got := automaticQuestionBankName("笔试_20261023_01", "示例单位", "示例单位", "逻辑判断"); got != "示例单位_逻辑判断" {
		t.Fatalf("大小写无关去重错误: %q", got)
	}
	if got := automaticQuestionBankName("笔试_20261023_01", "", "", "逻辑判断"); got != "笔试_20261023_01_逻辑判断" {
		t.Fatalf("无单位和出题方的稳定编号错误: %q", got)
	}
}

func TestQuestionBankFinalExportPersistsReviewedMetadataWithoutModel(t *testing.T) {
	a, store, img := archiveApp(t)
	a.configManager = config.NewConfigManager()
	emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	emit("solution", "answer")
	finish()
	current, _ := store.Snapshot()
	destination := t.TempDir()
	if err := a.ExportQuestionBankSegment(QuestionBankExportRequest{
		SessionID: current.ID, Company: "核对单位", Issuer: "核对出题方", Type: "逻辑判断",
		Name: "手工题库名", NameCustomized: true, Directory: destination, AutoOrganize: false,
	}); err != nil {
		t.Fatal(err)
	}
	a.questionBank.workers.Wait()
	snapshot, err := store.SnapshotByID(current.ID)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Company != "核对单位" || snapshot.Issuer != "核对出题方" || snapshot.Type != "逻辑判断" || snapshot.Name != "手工题库名" || !snapshot.NameCustomized {
		t.Fatalf("核对后的权威元数据未持久化: %+v", snapshot)
	}
	if a.GetQuestionBankStatus().LastExport.Markdown != "" {
		t.Fatal("RawOnly 最终导出意外生成整理稿")
	}
}

type fakeQuestionBankProvider struct {
	calls int
	body  string
}

func (p *fakeQuestionBankProvider) GenerateContent(context.Context, string, []llm.Message) (llm.Message, error) {
	p.calls++
	return llm.NewAssistantMessage(p.body), nil
}
func (p *fakeQuestionBankProvider) GenerateContentStream(context.Context, []llm.Message, llm.StreamCallback) (llm.Message, error) {
	return llm.Message{}, nil
}
func (p *fakeQuestionBankProvider) GetModels(context.Context) ([]string, error) { return nil, nil }
func (p *fakeQuestionBankProvider) TestChat(context.Context) error              { return nil }

func organizedQuestionBankBody(id string) string {
	return `{"sourceRecordId":"` + id + `","questions":[{"title":"题目","stem":"题干","category":"行测","type":"逻辑判断","options":[],"knowledgePoints":[],"keyPoints":[],"imageIndexes":[1],"reviewNote":"待核对"}]}`
}

func TestQuestionBankAllFailedBlocksOrganizedExportButAllowsRawOnly(t *testing.T) {
	a, store, img := archiveApp(t)
	a.configManager = config.NewConfigManager()
	emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	emit("solution", "answer")
	finish()
	current, _ := store.Snapshot()
	request := QuestionBankExportRequest{
		SessionID: current.ID, Type: "综合笔试", Name: "整理稿", Directory: t.TempDir(), AutoOrganize: true,
	}
	if err := a.ExportQuestionBankSegment(request); err == nil {
		t.Fatal("未经准备整理的请求直接导出了整理稿")
	}
	after, _ := store.Snapshot()
	if after.State != questionbank.Active {
		t.Fatal("准备校验失败却提前封存了当前段")
	}
	if _, err := store.SealCurrent(); err != nil {
		t.Fatal(err)
	}
	provider := &fakeQuestionBankProvider{body: "not json"}
	if err := store.OrganizeSession(context.Background(), current.ID, provider, "fake", nil); err == nil {
		t.Fatal("无效整理结果应记录失败")
	}
	draft, err := a.GetQuestionBankExportDraft(current.ID)
	if err != nil {
		t.Fatal(err)
	}
	if draft.OrganizeOutcome != questionbank.OrganizeOutcomeAllFailed || draft.OrganizeReady || draft.StructuredQuestions != 0 || draft.FailedOrganize != 1 {
		t.Fatalf("全部失败草稿状态错误: %+v", draft)
	}
	if err = a.ExportQuestionBankSegment(request); err == nil {
		t.Fatal("全部失败后仍允许导出整理稿")
	}
	request.AutoOrganize = false
	if err = a.ExportQuestionBankSegment(request); err != nil {
		t.Fatalf("全部失败后显式仅原稿应可导出: %v", err)
	}
	a.questionBank.workers.Wait()
	if provider.calls != 1 {
		t.Fatalf("最终本地导出不应再次调用模型: %d", provider.calls)
	}
	status := a.GetQuestionBankStatus()
	if status.LastExport.Markdown != "" || status.LastExport.RawMarkdown == "" {
		t.Fatalf("仅原稿导出结果错误: %+v", status.LastExport)
	}
}

func TestQuestionBankPartialExportRequiresExplicitAllowance(t *testing.T) {
	a, store, img := archiveApp(t)
	for i := 0; i < 2; i++ {
		emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
		emit("solution", "answer")
		finish()
	}
	current, _ := store.Snapshot()
	if _, err := store.SealCurrent(); err != nil {
		t.Fatal(err)
	}
	provider := &fakeQuestionBankProvider{body: organizedQuestionBankBody(current.Records[0].ID)}
	if err := store.OrganizeSession(context.Background(), current.ID, provider, "fake", nil); err == nil {
		t.Fatal("第二条来源不匹配应形成部分失败")
	}
	draft, err := a.GetQuestionBankExportDraft(current.ID)
	if err != nil {
		t.Fatal(err)
	}
	if draft.OrganizeOutcome != questionbank.OrganizeOutcomePartial || !draft.OrganizeReady || draft.OrganizedRecords != 1 || draft.StructuredQuestions != 1 || draft.FailedOrganize != 1 {
		t.Fatalf("部分完成草稿状态错误: %+v", draft)
	}
	request := QuestionBankExportRequest{
		SessionID: current.ID, Type: "综合笔试", Name: "部分整理稿", Directory: t.TempDir(), AutoOrganize: true,
	}
	if err = a.ExportQuestionBankSegment(request); err == nil {
		t.Fatal("部分失败未经明确允许仍导出")
	}
	request.AllowPartial = true
	if err = a.ExportQuestionBankSegment(request); err != nil {
		t.Fatal(err)
	}
	a.questionBank.workers.Wait()
	status := a.GetQuestionBankStatus()
	if status.LastExport.Markdown == "" || status.LastExport.RawMarkdown == "" || status.LastExport.Questions != 1 {
		t.Fatalf("部分整理稿导出错误: %+v", status.LastExport)
	}
	if provider.calls != 2 {
		t.Fatalf("最终本地导出不应再次调用模型: %d", provider.calls)
	}
}

func TestStructuredCapturePublishesOnlyAfterPersistence(t *testing.T) {
	for _, text := range []string{
		"## 最终答案汇总\n| 题号 | 题型 | 可填写答案 |\n|---|---|---|\n| 1 | 单选 | B |",
		"## 最终答案汇总\n| 题号 | 题型 | 可填写答案 |\n|---|---|---|\n| 1 | 填空 | 待核对 |",
		"plain answer without summary",
	} {
		t.Run(text, func(t *testing.T) {
			a, store, image := archiveApp(t)
			calls := 0
			capture, err := a.beginQuestionSolveCapture(context.Background(), config.Config{}, []string{image}, nil, func(event string, data ...interface{}) {
				if event != "solution" {
					return
				}
				calls++
				s, dirty := store.Snapshot()
				if dirty || s.Records[0].Status != questionbank.Completed {
					t.Fatal("published before persistence")
				}
				if len(data) != 2 {
					t.Fatalf("missing structured result: %v", data)
				}
				result, ok := data[1].(answersummary.Result)
				if !ok {
					t.Fatalf("wrong result type: %T", data[1])
				}
				if strings.Contains(text, "| B |") && result.CopyText != "B" {
					t.Fatal("copy text missing")
				}
				if !strings.Contains(text, "| B |") && result.CopyText != "" {
					t.Fatal("unsafe copy text")
				}
				if len(result.Items) != len(s.Records[0].AnswerItems) {
					t.Fatal("persisted items differ")
				}
			})
			if err != nil {
				t.Fatal(err)
			}
			capture.Emit("solution", text)
			if calls != 0 {
				t.Fatal("early terminal")
			}
			if !capture.Complete(true, &questionbank.ConversationSnapshot{Version: 1, Quality: questionbank.ConversationQualityPersisted}) {
				t.Fatal("completion failed")
			}
			if calls != 1 {
				t.Fatalf("terminal calls: %d", calls)
			}
			s, _ := store.Snapshot()
			detail := buildQuestionBankSessionDetail(s)
			if strings.Contains(text, "| B |") && detail.Records[0].AnswerCopyText != "B" {
				t.Fatal("history copy missing")
			}
		})
	}
}

func setQuestionBankTestConfig(t *testing.T, a *App, baseURL string) {
	setQuestionBankTestConfigProtocol(t, a, baseURL, "openai_chat")
}

func setQuestionBankTestConfigProtocol(t *testing.T, a *App, baseURL, apiProtocol string) {
	t.Helper()
	isolateUserConfigDirs(t)
	manager := config.NewConfigManager()
	payload, err := json.Marshal(config.Config{
		APIKey: "test-only-key", BaseURL: baseURL, Model: "test-only-model", APIProtocol: apiProtocol,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = manager.UpdateFromJSON(string(payload)); err != nil {
		t.Fatal(err)
	}
	a.configManager = manager
}

func makeQuestionBankOrganizeFailure(t *testing.T, store *questionbank.Store, sessionID string) {
	t.Helper()
	provider := &fakeQuestionBankProvider{body: "not json"}
	if err := store.OrganizeSession(context.Background(), sessionID, provider, "fake", nil); err == nil {
		t.Fatal("测试前置未形成整理失败")
	}
}

func TestRetryFailedQuestionBankRecordsPreconditions(t *testing.T) {
	t.Run("没有失败项", func(t *testing.T) {
		a, store, img := archiveApp(t)
		emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
		emit("solution", "answer")
		finish()
		snapshot, _ := store.Snapshot()
		if err := a.RetryFailedQuestionBankRecords(snapshot.ID); err == nil || !strings.Contains(err.Error(), "没有可重试") {
			t.Fatalf("没有失败项时返回错误不正确: %v", err)
		}
	})

	for _, state := range []string{"organizing", "closing"} {
		t.Run(state, func(t *testing.T) {
			a, store, img := archiveApp(t)
			emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
			emit("solution", "answer")
			finish()
			snapshot, _ := store.Snapshot()
			if _, err := store.SealCurrent(); err != nil {
				t.Fatal(err)
			}
			makeQuestionBankOrganizeFailure(t, store, snapshot.ID)
			if state == "organizing" {
				a.questionBank.organizing = true
			} else {
				a.questionBank.closing = true
			}
			if err := a.RetryFailedQuestionBankRecords(snapshot.ID); err == nil {
				t.Fatalf("%s 状态仍启动失败重试", state)
			}
		})
	}

	t.Run("缺少模型配置", func(t *testing.T) {
		a, store, img := archiveApp(t)
		emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
		emit("solution", "answer")
		finish()
		snapshot, _ := store.Snapshot()
		if _, err := store.SealCurrent(); err != nil {
			t.Fatal(err)
		}
		makeQuestionBankOrganizeFailure(t, store, snapshot.ID)
		isolateUserConfigDirs(t)
		a.configManager = config.NewConfigManager()
		if err := a.RetryFailedQuestionBankRecords(snapshot.ID); err == nil {
			t.Fatal("缺少模型配置时仍启动失败重试")
		}
	})
}

func TestRunQuestionBankOrganizeRejectsOversizedInstructionBeforeSealing(t *testing.T) {
	a, store, img := archiveApp(t)
	emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	emit("solution", "answer")
	finish()
	before, _ := store.Snapshot()
	err := a.RunQuestionBankOrganize(QuestionBankOrganizeRequest{
		SessionID: before.ID, CustomInstruction: strings.Repeat("题", 1001),
	})
	if err == nil || err.Error() != "自定义整理要求最多 1000 字" {
		t.Fatalf("超限错误不符: %v", err)
	}
	after, err := store.SnapshotByID(before.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.State != questionbank.Active || a.GetQuestionBankStatus().Organizing {
		t.Fatal("超限指令触发了封存或整理")
	}
}

func TestRunQuestionBankOrganizeRetriesOnlyFailureWithCustomInstruction(t *testing.T) {
	a, store, img := archiveApp(t)
	for i := 0; i < 2; i++ {
		emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
		emit("solution", "answer")
		finish()
	}
	snapshot, _ := store.Snapshot()
	if _, err := store.SealCurrent(); err != nil {
		t.Fatal(err)
	}
	firstPass := &fakeQuestionBankProvider{body: organizedQuestionBankBody(snapshot.Records[0].ID)}
	if err := store.OrganizeSession(context.Background(), snapshot.ID, firstPass, "fake", nil); err == nil {
		t.Fatal("第二条来源不匹配应形成部分失败")
	}

	var calls atomic.Int32
	instruction := strings.Repeat("题", 1000)
	encoded, err := json.Marshal(instruction)
	if err != nil {
		t.Fatal(err)
	}
	body := organizedQuestionBankBody(snapshot.Records[1].ID)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("意外请求路径: %s", r.URL.Path)
		}
		var request struct {
			Messages []struct {
				Role    string
				Content json.RawMessage
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("无法读取模型请求: %v", err)
		} else if len(request.Messages) != 2 || request.Messages[1].Role != "user" {
			t.Error("模型请求缺少用户消息")
		} else {
			var parts []llm.ContentPart
			if err := json.Unmarshal(request.Messages[1].Content, &parts); err != nil {
				t.Errorf("无法读取用户消息的文本段: %v", err)
			} else if len(parts) != 3 || !strings.Contains(parts[0].Text, snapshot.Records[1].ID) ||
				!strings.HasSuffix(parts[2].Text, "\n"+string(encoded)) {
				t.Error("模型请求未包含失败记录和独立的补充整理要求")
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"id":     "test",
			"object": "chat.completion",
			"choices": []interface{}{map[string]interface{}{
				"index": 0,
				"message": map[string]interface{}{
					"role":    "assistant",
					"content": body,
				},
				"finish_reason": "stop",
			}},
		})
	}))
	defer server.Close()
	setQuestionBankTestConfig(t, a, server.URL+"/v1")

	preferences := QuestionBankPreferences{ArchiveDir: store.Root(), AutoOrganize: true}
	if err := a.UpdateQuestionBankPreferences(preferences); err != nil {
		t.Fatal(err)
	}
	preferencesPath, err := bankPreferencesPath()
	if err != nil {
		t.Fatal(err)
	}
	beforePreferences, err := os.ReadFile(preferencesPath)
	if err != nil {
		t.Fatal(err)
	}

	if err := a.RunQuestionBankOrganize(QuestionBankOrganizeRequest{
		SessionID: snapshot.ID, CustomInstruction: " \n" + instruction + " ", RetryFailedOnly: true,
	}); err != nil {
		t.Fatal(err)
	}
	a.questionBank.workers.Wait()
	if calls.Load() != 1 {
		t.Fatalf("失败重试请求次数错误: %d", calls.Load())
	}
	result, err := store.SnapshotByID(snapshot.ID)
	if err != nil {
		t.Fatal(err)
	}
	summary := questionbank.SummarizeOrganizeState(result)
	if summary.Outcome != questionbank.OrganizeOutcomeComplete || summary.OrganizedRecords != 2 || summary.StructuredQuestions != 2 || summary.FailedRecords != 0 {
		t.Fatalf("失败项恢复后的汇总错误: %+v", summary)
	}
	if result.Records[0].Questions[0].Title != "题目" || result.Records[1].OrganizeError != "" || result.Records[1].OrganizeFailure != nil {
		t.Fatal("成功项被改写或失败项错误未清理")
	}
	status := a.GetQuestionBankStatus()
	if status.Organizing || !strings.Contains(status.Message, "整理完成") {
		t.Fatalf("失败重试完成状态错误: %+v", status)
	}
	manifest, err := os.ReadFile(filepath.Join(store.Root(), "_记录", snapshot.ID, "session.json"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(manifest, []byte(instruction)) || bytes.Contains(manifest, []byte("customInstruction")) {
		t.Fatal("补充整理要求写入了 session.json")
	}
	afterPreferences, err := os.ReadFile(preferencesPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(beforePreferences, afterPreferences) {
		t.Fatal("整理请求修改了题库偏好文件")
	}
}

func TestPrepareQuestionBankSegmentUsesExplicitAnthropicProvider(t *testing.T) {
	a, store, img := archiveApp(t)
	emit, finish := a.captureQuestion(context.Background(), config.Config{}, []string{img}, a.EmitEvent)
	emit("solution", "answer")
	finish()
	snapshot, _ := store.Snapshot()
	body := organizedQuestionBankBody(snapshot.Records[0].ID)
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/v1/messages" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		var request map[string]any
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		messages := request["messages"].([]any)
		parts := messages[0].(map[string]any)["content"].([]any)
		imageFound := false
		for _, part := range parts {
			if part.(map[string]any)["type"] == "image" {
				imageFound = true
			}
		}
		if !imageFound {
			t.Fatalf("native image block missing: %#v", request)
		}
		encoded, _ := json.Marshal(body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"msg-test","type":"message","role":"assistant","model":"test-model","stop_reason":"end_turn","stop_sequence":null,"content":[{"type":"text","text":` + string(encoded) + `}],"usage":{"input_tokens":1,"output_tokens":1}}`))
	}))
	defer server.Close()
	setQuestionBankTestConfigProtocol(t, a, server.URL, "anthropic_messages")
	if err := a.PrepareQuestionBankSegment(snapshot.ID); err != nil {
		t.Fatal(err)
	}
	a.questionBank.workers.Wait()
	result, err := store.SnapshotByID(snapshot.ID)
	if err != nil {
		t.Fatal(err)
	}
	summary := questionbank.SummarizeOrganizeState(result)
	if calls.Load() != 1 || summary.Outcome != questionbank.OrganizeOutcomeComplete || summary.StructuredQuestions != 1 {
		t.Fatalf("calls=%d summary=%+v", calls.Load(), summary)
	}
}
