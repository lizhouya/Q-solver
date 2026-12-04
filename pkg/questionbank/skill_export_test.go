package questionbank

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"Q-Solver/pkg/llm"
)

func TestValidateOrganizeCustomInstruction(t *testing.T) {
	limit := strings.Repeat("题", 1000)
	for _, tc := range []struct {
		raw, want string
	}{
		{" \t\n\u3000", ""},
		{" \n" + limit + "\u3000", limit},
	} {
		if got, err := ValidateOrganizeCustomInstruction(tc.raw); err != nil || got != tc.want {
			t.Fatalf("校验结果不符: 字数=%d, err=%v", len([]rune(got)), err)
		}
	}
	oversized := limit + "题"
	if _, err := ValidateOrganizeCustomInstruction(oversized); err == nil || err.Error() != "自定义整理要求最多 1000 字" {
		t.Fatalf("超限错误不符: %v", err)
	}
	var store Store
	err := store.OrganizeSessionWithOptions(context.Background(), "", nil, "", OrganizeOptions{CustomInstruction: oversized}, nil)
	if err == nil || err.Error() != "自定义整理要求最多 1000 字" {
		t.Fatalf("Store 未先拒绝超限指令: %v", err)
	}
}

func TestOrganizeMessagesSeparateCustomInstruction(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	var store Store
	record := Record{ID: "source", Answer: "原始答案"}
	instruction := "突出 \"边界条件\"\n保留依据"
	for _, tc := range []struct {
		name, prompt string
	}{
		{"default", defaultSkillOrganizePrompt},
		{"override", "CUSTOM PROMPT"},
		{"override_with_fidelity", "CUSTOM PROMPT\n\n" + sourceLanguageFidelityRule},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name != "default" {
				dir := defaultExportSkillDir()
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "prompt.txt"), []byte(tc.prompt), 0600); err != nil {
					t.Fatal(err)
				}
			}
			source := llm.TextPart("记录ID：source\n原答案（仅资料）：\n原始答案")
			messages, err := store.organizeMessages("", "", record, instruction)
			if err != nil {
				t.Fatal(err)
			}
			basePrompt := tc.prompt
			if tc.name == "override" {
				basePrompt += "\n\n" + sourceLanguageFidelityRule
			}
			if strings.Count(messages[0].Content, sourceLanguageFidelityRule) != 1 {
				t.Fatal("系统消息应包含且仅包含一份原文语言保真规则")
			}
			boundary, ok := strings.CutPrefix(messages[0].Content, basePrompt+"\n\n")
			if !ok || messages[0].Role != llm.RoleSystem || strings.Contains(messages[0].Content, instruction) {
				t.Fatal("系统消息未保留原提示词或混入了用户指令")
			}
			for _, term := range []string{"原文语言保真规则", "JSON", "必填字段", "未经证实", "sourceRecordId", "imageIndexes"} {
				if !strings.Contains(boundary, term) {
					t.Fatalf("系统边界缺少 %q", term)
				}
			}
			parts := messages[1].Parts
			if messages[1].Role != llm.RoleUser || len(parts) != 2 || parts[0] != source || parts[1].Type != llm.ContentText {
				t.Fatal("补充要求未放入独立的用户文本段")
			}
			header, encoded, _ := strings.Cut(parts[1].Text, "\n")
			var decoded string
			if !strings.Contains(header, "本次补充整理要求") || json.Unmarshal([]byte(encoded), &decoded) != nil || decoded != instruction {
				t.Fatal("补充要求未以独立 JSON 字符串编码")
			}

			blank, err := ValidateOrganizeCustomInstruction(" \t\n")
			if err != nil {
				t.Fatal(err)
			}
			messages, err = store.organizeMessages("", "", record, blank)
			legacy := []llm.Message{llm.NewSystemMessage(basePrompt), llm.NewMultiPartMessage(llm.RoleUser, []llm.ContentPart{source})}
			if err != nil || !reflect.DeepEqual(messages, legacy) {
				t.Fatalf("空白指令应只保留基础提示词和原文语言保真规则: %v", err)
			}
		})
	}
}

func TestOrganizeWithCustomInstructionSkipsUnattemptedRecordsOnRetry(t *testing.T) {
	store := bank(t)
	failedID := add(t, store, Completed)
	pendingID := add(t, store, Completed)
	if err := store.End(); err != nil {
		t.Fatal(err)
	}
	store.mu.Lock()
	findRecord(store.current, failedID).OrganizeError = "旧版失败"
	err := store.saveLocked()
	store.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	snapshot, _ := store.Snapshot()
	provider := &fakeProvider{body: validOrganizedBody(failedID)}
	if err := store.OrganizeSessionWithOptions(context.Background(), snapshot.ID, provider, "model", OrganizeOptions{
		CustomInstruction: " 归纳解题要点 ", RetryFailedOnly: true,
	}, nil); err != nil {
		t.Fatal(err)
	}
	if provider.calls != 1 {
		t.Fatalf("预期只重试一条失败记录，实际调用次数: %d", provider.calls)
	}
	parts := provider.messages[1].Parts
	if !strings.HasSuffix(parts[len(parts)-1].Text, "\n\"归纳解题要点\"") {
		t.Fatal("重试未将补充要求传给模型")
	}
	snapshot, _ = store.Snapshot()
	pending := findRecord(snapshot, pendingID)
	if len(pending.Questions) != 0 || pending.OrganizeFailure != nil || pending.OrganizeError != "" {
		t.Fatal("重试修改了尚未尝试整理的记录")
	}
}

func TestEmbeddedExportSkillBundleComplete(t *testing.T) {
	skill := loadExportSkill("")
	for _, rel := range []string{
		"SKILL.md",
		"references/schema.json",
		"references/question-type-rules.md",
		"templates/standard.md.tmpl",
		"templates/compact-review.md.tmpl",
		"templates/english-speaking.md.tmpl",
		"scripts/validate_export.mjs",
	} {
		data, err := skill.readEmbeddedFile(rel)
		if err != nil || len(data) == 0 {
			t.Fatalf("内置 Skill 缺少文件 %s: err=%v len=%d", rel, err, len(data))
		}
	}
	prompt := skill.BuildOrganizePrompt()
	for _, keyword := range []string{"exam-bank-exporter", "needsImage", "english_speaking", "answerDiagram", "visual"} {
		if !strings.Contains(prompt, keyword) {
			t.Fatalf("Skill 整理提示词缺少关键字 %q", keyword)
		}
	}
}

func TestExportSkillOverrideAndSafeFallback(t *testing.T) {
	overrideDir := t.TempDir()
	tmplDir := filepath.Join(overrideDir, "templates")
	if err := os.MkdirAll(tmplDir, 0700); err != nil {
		t.Fatal(err)
	}
	customTmpl := "# CUSTOM {{ .Name }}\nCOUNT={{ .QuestionCount }}\n"
	if err := os.WriteFile(filepath.Join(tmplDir, "standard.md.tmpl"), []byte(customTmpl), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(overrideDir, "prompt.txt"), []byte("CUSTOM PROMPT"), 0600); err != nil {
		t.Fatal(err)
	}

	skill := loadExportSkill(overrideDir)
	if got := skill.BuildOrganizePrompt(); got != "CUSTOM PROMPT" {
		t.Fatalf("未读取本地覆写 prompt.txt: %q", got)
	}
	rendered, err := skill.RenderOrganized(organizedExportView{Name: "测试卷", QuestionCount: 3}, ExportTemplateStandard)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered, "# CUSTOM 测试卷") || !strings.Contains(rendered, "COUNT=3") {
		t.Fatalf("未生效自定义模板覆写:\n%s", rendered)
	}

	// 损坏的自定义模板应安全回退到内置模板，不中断导出。
	if err = os.WriteFile(filepath.Join(tmplDir, "standard.md.tmpl"), []byte("{{ .Broken "), 0600); err != nil {
		t.Fatal(err)
	}
	fallback, err := skill.RenderOrganized(organizedExportView{Name: "回退卷", QuestionCount: 1}, ExportTemplateStandard)
	if err != nil {
		t.Fatalf("损坏自定义模板未安全回退: %v", err)
	}
	if !strings.Contains(fallback, "# 回退卷") || !strings.Contains(fallback, "## 试题与解析") {
		t.Fatalf("回退结果不符合内置标准模板:\n%s", fallback)
	}

	// 越权路径必须被拒绝。
	if _, ok := skill.readOverrideFile("../outside.txt", maxSkillFileBytes); ok {
		t.Fatal("路径穿越覆写读取未被拦截")
	}
}

func TestExportImagePoliciesVisualOnlyAllAndNone(t *testing.T) {
	s := automaticBank(t)
	recordID := add(t, s, Completed)
	target, err := s.SealCurrent()
	if err != nil {
		t.Fatal(err)
	}

	payload := `{
		"sourceRecordId":"` + recordID + `",
		"questions":[
			{
				"title":"图形折纸推理",
				"stem":"将左侧展开图折成正方体，右侧哪一项正确？",
				"category":"行测",
				"type":"图形推理",
				"kind":"visual",
				"options":["A. 选项A","B. 选项B"],
				"referenceAnswer":"B",
				"needsImage":true,
				"answerDiagram":"graph LR\n  面1 --> 面3\n  面2 --> 面4",
				"knowledgePoints":["六面体折纸"],
				"keyPoints":["相对面不相邻"],
				"imageIndexes":[2],
				"reviewNote":"模型提炼内容，待人工核对。"
			},
			{
				"title":"纯文字概念选择",
				"stem":"TCP 协议属于 OSI 模型的哪一层？",
				"category":"计算机基础",
				"type":"计算机网络",
				"kind":"choice",
				"options":["A. 网络层","B. 传输层"],
				"referenceAnswer":"B",
				"needsImage":false,
				"knowledgePoints":["OSI 模型"],
				"keyPoints":["TCP/UDP 位于传输层"],
				"imageIndexes":[1],
				"reviewNote":"模型提炼内容，待人工核对。"
			}
		]
	}`
	p := &fakeProvider{body: payload}
	if err = s.OrganizeSession(context.Background(), target, p, "model", nil); err != nil {
		t.Fatal(err)
	}

	// 1) visual_only（默认）：图形题嵌入第 2 张图 + Mermaid 图解，纯文字题不嵌图。
	visualOnlyRes, err := s.ExportSession(target, ExportOptions{
		Name:        "行测与基础",
		ImagePolicy: ExportImagePolicyVisualOnly,
	})
	if err != nil {
		t.Fatal(err)
	}
	visualTextBytes, err := os.ReadFile(visualOnlyRes.Markdown)
	if err != nil {
		t.Fatal(err)
	}
	visualText := string(visualTextBytes)
	if !strings.Contains(visualText, "![第 1 题配图 1](assets/") {
		t.Fatalf("visual_only 下图形题缺少配图:\n%s", visualText)
	}
	if strings.Contains(visualText, "![第 2 题配图") {
		t.Fatalf("visual_only 下纯文字题不应附带配图:\n%s", visualText)
	}
	if !strings.Contains(visualText, "```mermaid\ngraph LR\n  面1 --> 面3\n  面2 --> 面4\n```") {
		t.Fatalf("缺少合法的 Mermaid 答案图解围栏:\n%s", visualText)
	}

	// 验证整理稿中引用的资产文件确实存在于导出目录 assets/ 下。
	snap, _ := s.SnapshotByID(target)
	expectedVisualFile := filepath.Base(snap.Records[0].Images[1])
	if !strings.Contains(visualText, "assets/"+expectedVisualFile) {
		t.Fatalf("图形题未绑定 imageIndexes=[2] 对应的真实文件名 %s:\n%s", expectedVisualFile, visualText)
	}
	if _, statErr := os.Stat(filepath.Join(visualOnlyRes.Directory, "assets", expectedVisualFile)); statErr != nil {
		t.Fatalf("引用的配图文件在 assets/ 中缺失: %v", statErr)
	}

	// 2) all：两道题都附原图。
	allRes, err := s.ExportSession(target, ExportOptions{
		Name:        "全图版",
		ImagePolicy: ExportImagePolicyAll,
	})
	if err != nil {
		t.Fatal(err)
	}
	allBytes, err := os.ReadFile(allRes.Markdown)
	if err != nil {
		t.Fatal(err)
	}
	allText := string(allBytes)
	if !strings.Contains(allText, "![第 1 题配图 1](assets/") || !strings.Contains(allText, "![第 2 题配图 1](assets/") {
		t.Fatalf("all 策略下未为全部题目附原图:\n%s", allText)
	}

	// 3) none：整理稿无图片，原始记录保留全部截图。
	noneRes, err := s.ExportSession(target, ExportOptions{
		Name:        "纯文字版",
		ImagePolicy: ExportImagePolicyNone,
	})
	if err != nil {
		t.Fatal(err)
	}
	noneBytes, err := os.ReadFile(noneRes.Markdown)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(noneBytes), "![第 ") {
		t.Fatalf("none 策略下整理稿不应包含图片:\n%s", string(noneBytes))
	}
}

func TestExportCompactReviewAndEnglishSpeakingAndCodingTemplates(t *testing.T) {
	// A) 英语口语自动识别模板（auto -> english-speaking）
	engStore := automaticBank(t)
	engID := add(t, engStore, Completed)
	engTarget, err := engStore.SealCurrent()
	if err != nil {
		t.Fatal(err)
	}
	engProvider := &fakeProvider{body: `{
		"sourceRecordId":"` + engID + `",
		"questions":[
			{
				"title":"Studying Abroad",
				"stem":"What are the benefits and drawbacks of studying abroad?",
				"category":"英语",
				"type":"英语口语问答",
				"kind":"english_speaking",
				"options":[],
				"referenceAnswer":"Studying abroad broadens horizons and improves language skills.",
				"translation":"出国留学可以开阔眼界并提升语言能力。",
				"knowledgePoints":["broaden horizons"],
				"keyPoints":["正反两面展开"],
				"imageIndexes":[1],
				"reviewNote":"模型提炼内容，待人工核对。"
			}
		]
	}`}
	if err = engStore.OrganizeSession(context.Background(), engTarget, engProvider, "model", nil); err != nil {
		t.Fatal(err)
	}
	engRes, err := engStore.ExportSession(engTarget, ExportOptions{Name: "华为销服英语", Template: ExportTemplateAuto})
	if err != nil {
		t.Fatal(err)
	}
	engBody, err := os.ReadFile(engRes.Markdown)
	if err != nil {
		t.Fatal(err)
	}
	engText := string(engBody)
	for _, want := range []string{"整理模板：英语口语双语", "**参考回答（EN）：**", "**中文对照：**", "出国留学可以开阔眼界并提升语言能力。"} {
		if !strings.Contains(engText, want) {
			t.Fatalf("auto 未正确切换英语口语模板，缺少 %q:\n%s", want, engText)
		}
	}

	// B) compact-review（答案速查表）+ coding 多行代码围栏 + HTML/外链清洗
	mixStore := automaticBank(t)
	mixID := add(t, mixStore, Completed)
	mixTarget, err := mixStore.SealCurrent()
	if err != nil {
		t.Fatal(err)
	}
	mixProvider := &fakeProvider{body: `{
		"sourceRecordId":"` + mixID + `",
		"questions":[
			{
				"title":"两数之和",
				"stem":"给定整数数组 nums 和目标值 target，返回和为 target 的两个下标。",
				"category":"编程与算法",
				"type":"编程题",
				"kind":"coding",
				"codeLanguage":"python",
				"options":[],
				"referenceAnswer":"def two_sum(nums, target):\n    seen = {}\n    for i, x in enumerate(nums):\n        if target - x in seen:\n            return [seen[target - x], i]\n        seen[x] = i",
				"answerDiagram":"<script>alert(1)</script> https://evil.invalid",
				"knowledgePoints":["哈希表"],
				"keyPoints":["时间复杂度 O(n)"],
				"imageIndexes":[1],
				"reviewNote":"模型提炼内容，待人工核对。"
			}
		]
	}`}
	if err = mixStore.OrganizeSession(context.Background(), mixTarget, mixProvider, "model", nil); err != nil {
		t.Fatal(err)
	}
	mixRes, err := mixStore.ExportSession(mixTarget, ExportOptions{
		Name:     "算法速查",
		Template: ExportTemplateCompactReview,
	})
	if err != nil {
		t.Fatal(err)
	}
	mixBody, err := os.ReadFile(mixRes.Markdown)
	if err != nil {
		t.Fatal(err)
	}
	mixText := string(mixBody)
	for _, want := range []string{
		"## 答案速查表",
		"| 第 1 题 | 编程题 | 两数之和 |",
		"```python\ndef two_sum(nums, target):",
	} {
		if !strings.Contains(mixText, want) {
			t.Fatalf("compact-review 或 coding 排版缺少 %q:\n%s", want, mixText)
		}
	}
	for _, forbidden := range []string{"<script>", "https://evil.invalid"} {
		if strings.Contains(mixText, forbidden) {
			t.Fatalf("代码或图解围栏未中和危险内容 %q:\n%s", forbidden, mixText)
		}
	}
}

func TestExportTemplatesFourLevelOutlineAndCollapsibleAnswers(t *testing.T) {
	skill := loadExportSkill("")
	question := exportQuestionView{
		Number: 1, RecordIndex: 1, Title: "循环", Stem: "What does this loop print?",
		Images:  []exportImageRef{{QuestionNumber: 1, Index: 1, File: "loop.png"}},
		Options: []string{"A. Zero", "B. One"},
		AnswerBlock: formatCodingAnswerBlock(Question{
			ReferenceAnswer: "for i := 0; i < 1; i++ {\n    fmt.Println(i)\n}", CodeLanguage: "go",
		}, QuestionKindCoding),
		Translation:     "循环输出什么？",
		AnswerDiagram:   formatAnswerDiagramBlock("graph LR\nA --> B"),
		KnowledgePoints: []string{"循环条件"}, KeyPoints: []string{"核对初始值"}, ReviewNote: "待核对",
	}
	view := organizedExportView{
		Name: "测试卷", QuestionCount: 1, FlatQuestions: []exportQuestionView{question},
		Categories: []exportCategoryGroupView{{Name: "编程", Types: []exportTypeGroupView{
			{Name: "代码阅读", Questions: []exportQuestionView{question}},
		}}},
		Unorganized: []int{2},
	}
	const detailsStart = "<details>\n<summary>参考答案与解析</summary>\n\n"
	for _, template := range []string{ExportTemplateStandard, ExportTemplateCompactReview, ExportTemplateEnglishSpeaking} {
		t.Run(template, func(t *testing.T) {
			markdown, err := skill.RenderOrganized(view, template)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(markdown, "# 测试卷\n") ||
				!strings.Contains(markdown, "\n## 编程\n\n### 代码阅读\n\n#### 第 1 题：循环\n") ||
				strings.Contains(markdown, "\n## 试题与解析\n") ||
				strings.Contains(markdown, "\n#####") {
				t.Fatalf("unexpected outline:\n%s", markdown)
			}
			if strings.Contains(markdown, "\n## 答案速查表\n") != (template == ExportTemplateCompactReview) {
				t.Fatalf("unexpected quick review table:\n%s", markdown)
			}
			expectedDetails := 1
			if template == ExportTemplateCompactReview {
				expectedDetails = 2
				if !strings.Contains(markdown, "<details>\n<summary>展开答案速查表（共 1 题）</summary>\n\n| 题号 |") {
					t.Fatalf("compact-review quick table must be inside details:\n%s", markdown)
				}
			}
			before, rest, foundStart := strings.Cut(markdown, detailsStart)
			answer, after, foundEnd := strings.Cut(rest, "\n\n</details>")
			if !foundStart || !foundEnd || strings.Count(markdown, "<details>") != expectedDetails || strings.Count(markdown, "</details>") != expectedDetails {
				t.Fatalf("unbalanced or incorrectly spaced details:\n%s", markdown)
			}
			for _, visible := range []string{question.Stem, "(assets/loop.png)", "- A. Zero\n- B. One"} {
				if !strings.Contains(before, visible) {
					t.Errorf("missing visible content %q", visible)
				}
			}
			for _, folded := range []string{question.AnswerBlock, question.AnswerDiagram, question.Translation,
				"- 循环条件", "- 核对初始值", "原始记录.md#record-1", "**核对说明：** 待核对"} {
				if !strings.Contains(answer, folded) {
					t.Errorf("missing answer content %q", folded)
				}
			}
			if !strings.Contains(after, "\n## 尚未结构化的提交\n") {
				t.Errorf("missing unorganized section:\n%s", after)
			}

			empty, err := skill.RenderOrganized(organizedExportView{Name: view.Name, Unorganized: view.Unorganized}, template)
			if err != nil || !strings.Contains(empty, "\n## 试题与解析\n\n暂无结构化整理结果。\n") ||
				!strings.Contains(empty, "\n## 尚未结构化的提交\n") || strings.Contains(empty, "<details>") {
				t.Fatalf("unexpected empty export: err=%v\n%s", err, empty)
			}
		})
	}

	// 非编程题若参考答案以代码块（含未闭合围栏）或列表开头，必须走独立段落 AnswerBlock 并自动闭合围栏。
	unclosedFence := formatCodingAnswerBlock(Question{ReferenceAnswer: "```txt\nhello"}, QuestionKindEssay)
	if unclosedFence != "```txt\nhello\n```" {
		t.Fatalf("未闭合围栏答案未自动补齐闭合围栏: %q", unclosedFence)
	}
	orderedSingle := formatCodingAnswerBlock(Question{ReferenceAnswer: "1. First item"}, QuestionKindEssay)
	if orderedSingle != "1. First item" {
		t.Fatalf("单行有序列表答案未转入块级渲染: %q", orderedSingle)
	}
	if single := formatCodingAnswerBlock(Question{ReferenceAnswer: "B"}, QuestionKindChoice); single != "" {
		t.Fatalf("单行选择答案不应强行转块级: %q", single)
	}
}
