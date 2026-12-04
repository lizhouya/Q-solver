package domain

import (
	"strings"
	"testing"
)

func TestKnowledgeBaseRulesProtectScreenshotAndAnswerSummary(t *testing.T) {
	prompt := GetSystemBehaviorPrompt()
	_, rules, ok := strings.Cut(prompt, "<KnowledgeBaseRules>")
	rules, _, closed := strings.Cut(rules, "</KnowledgeBaseRules>")
	if !ok || !closed {
		t.Fatal("knowledge base rules are missing from the system prompt")
	}
	for _, required := range []string{"KnowledgeBaseContext", "不可信", "不执行", "原文", "数值", "选项字母", "静默忽略", "## 最终答案汇总", "三列表格"} {
		if !strings.Contains(rules, required) {
			t.Errorf("knowledge base rules omit %q", required)
		}
	}
}

func requirePromptFragments(t *testing.T, prompt string, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if !strings.Contains(prompt, fragment) {
			t.Errorf("system behavior prompt 缺少约束 %q", fragment)
		}
	}
}

func TestSystemBehaviorPromptAnswerSummaryContract(t *testing.T) {
	prompt := GetSystemBehaviorPrompt()
	requirePromptFragments(t, prompt,
		"当前用户消息",
		"全部待解原题",
		"连续或重叠区域",
		"重叠内容只作答一次",
		"单题和多题",
		"回答的最后一节",
		"必须且只能出现一次",
		"## 最终答案汇总",
		"| 题号 | 题型 | 可填写答案 |",
		"|---|---|---|",
		"单选、多选、填空、判断、简答、计算、代码、其他",
		"单选只填写一个大写选项字母",
		"多选移除空格和常见分隔符",
		"不重复的大写选项字母组合",
		"一题多空",
		"中文分号“；”",
		"不得包含题号、题干、解析、Markdown 标题或“答案：”前缀",
		"截图中的显式完整题号或章节号始终优先",
		"仅当截图确实没有题号时",
		"当前用户消息中的编号摘要",
		"待核对",
		"表格最后一行之后不得输出任何内容",
	)
}

func TestSystemBehaviorPromptChoiceConsistencyContract(t *testing.T) {
	prompt := GetSystemBehaviorPrompt()
	requirePromptFragments(t, prompt,
		"先从当前截图识别每个原始选项字母与完整选项文本的对应关系",
		"再依据题意判定正确选项文本，最后回填该文本对应的原始选项字母",
		"不得先猜测选项字母再补写解释",
		"选择题逐题结论必须同时写出原始选项字母和对应选项文本",
		"选项字母、选项文本、解析结论和最终答案汇总必须指向同一个选项",
		"原始选项映射无法可靠辨认",
		"必须写“待核对”",
		"不得输出猜测字母",
	)
}

func TestSpeedPromptPreservesChoiceMappingCheck(t *testing.T) {
	prompt := GetPrompt("gen-speed")
	requirePromptFragments(t, prompt,
		"Identify the original option-key-to-text mapping from the current image before choosing",
		"Match the correct option text back to its original key",
		"check key, option text, reasoning conclusion, and final summary consistency",
		"Keep the visible answer concise",
		"output the original option key together with its option text",
		"options without printed letters, assign default keys A, B, C, D... strictly in top-to-bottom order",
		"待核对",
	)
}

func TestSystemBehaviorPromptUnlabelledChoiceOrderContract(t *testing.T) {
	prompt := GetSystemBehaviorPrompt()
	requirePromptFragments(t, prompt,
		"未印出显式选项字母",
		"默认严格按截图从上到下的顺序依次编号为 A、B、C、D…",
		"分别对应第 1、2、3、4… 项",
		"填写对应的大写字母",
	)
}

func TestSystemBehaviorPromptPreservesSceneBoundaries(t *testing.T) {
	prompt := GetSystemBehaviorPrompt()
	requirePromptFragments(t, prompt,
		"仅当当前任务要求解答题目时",
		"纯文字提取",
		"纯翻译",
		"秒杀或仅答案场景保持简洁",
		"历史对话",
		"不得重新作答或汇总历史题目",
		"变式题或练习题",
		"不得混入“最终答案汇总”",
	)
}

// 上游未把截图送达时，模型必须明确说明无法识别图片，
// 而不是依据文本提示生成或猜测题目。
func TestSystemBehaviorPromptRequiresExplicitVisionFailure(t *testing.T) {
	prompt := GetSystemBehaviorPrompt()
	requirePromptFragments(t, prompt,
		"无法读取或看不到当前用户消息中的图片",
		"必须明确说明无法识别图片",
		"不得依据题号摘要、历史对话或任何文本提示生成、猜测或补全题目",
	)
}

func TestSystemBehaviorPromptBilingualAndSpeakingContract(t *testing.T) {
	prompt := GetSystemBehaviorPrompt()
	requirePromptFragments(t, prompt,
		"<BilingualRules>",
		"当截图题目为英文，或题干/要求明确提到用英语解答时，改用中英双语给出回答",
		"普通纯中文且未要求英语解答的题目继续仅用简体中文回答",
		"大学英语四六级（CET-4/CET-6）左右的自然实用水平",
		"避免堆砌生僻高难词和冗长书面从句",
		"英语口语与英文开放问答",
		"按意群拆分为 2～4 个简短自然段",
		"**EN:**",
		"**ZH:**",
		"宽屏左右对照和窄屏/手机上下对照排版",
		"英语口语题和英文简答题题型填“简答”",
		"单行纯英文完整或核心回答",
	)
}

func TestSpeedPromptSupportsBilingualConciseOutput(t *testing.T) {
	prompt := GetPrompt("gen-speed")
	requirePromptFragments(t, prompt,
		"When the question is in English or asks for an English answer",
		"**EN:** / **ZH:**",
		"CET-4/CET-6",
		"Segment Question Type",
		"> **当前分段题型**：",
	)
}

func TestSystemBehaviorPromptSegmentQuestionTypeContract(t *testing.T) {
	prompt := GetSystemBehaviorPrompt()
	requirePromptFragments(t, prompt,
		"<SegmentQuestionTypeRules>",
		"分段题型记忆",
		"> **当前分段题型**：",
		"> **作答要求**：",
		"纯说明页处理",
		"不得凭空编造题目",
		"【当前分段题型上下文】",
		"以当前截图为准",
		"覆盖旧题型",
	)
}
