package answersummary

import (
	"strings"
	"testing"
)

func TestParseQuestionTypeContextStandardBlockquote(t *testing.T) {
	md := strings.Join([]string{
		"> **当前分段题型**：英语口语问答",
		"> **作答要求**：使用大学英语四六级左右自然表达，分 2～4 段中英双语对照输出。",
		"",
		"已记住当前分段题型，请继续截图发送具体口语题目。",
	}, "\n")

	got, ok := ParseQuestionTypeContext(md)
	if !ok {
		t.Fatal("应解析出当前分段题型")
	}
	if got.TypeName != "英语口语问答" {
		t.Fatalf("TypeName = %q, want %q", got.TypeName, "英语口语问答")
	}
	if got.Guidance != "使用大学英语四六级左右自然表达，分 2～4 段中英双语对照输出。" {
		t.Fatalf("Guidance = %q", got.Guidance)
	}
}

func TestParseQuestionTypeContextVariantsAndSkipsCodeAndSummary(t *testing.T) {
	md := strings.Join([]string{
		"```markdown",
		"> **当前分段题型**：代码块里的假题型",
		"> **作答要求**：不应被解析",
		"```",
		"",
		"- **当前题型:** 不定项选择题",
		"- **答题方向:** 每题可能有 1~4 个正确选项，逐项核对。",
		"",
		"## 最终答案汇总",
		"| 题号 | 题型 | 可填写答案 |",
		"|---|---|---|",
		"| 1 | 多选 | AC |",
		"> **当前分段题型**：汇总表后的噪声",
	}, "\n")

	got, ok := ParseQuestionTypeContext(md)
	if !ok {
		t.Fatal("应解析出正文中的有效题型")
	}
	if got.TypeName != "不定项选择题" {
		t.Fatalf("TypeName = %q, want %q", got.TypeName, "不定项选择题")
	}
	if !strings.Contains(got.Guidance, "逐项核对") {
		t.Fatalf("Guidance 未正确提取: %q", got.Guidance)
	}
}

func TestParseQuestionTypeContextRejectsPlaceholders(t *testing.T) {
	for _, sample := range []string{
		"> **当前分段题型**：待核对",
		"> **当前分段题型**：无",
		"> **当前分段题型**：N/A",
		"普通解题回答，没有题型声明。",
	} {
		if got, ok := ParseQuestionTypeContext(sample); ok || !got.IsEmpty() {
			t.Fatalf("无效/空输入 %q 不应解析出题型，实际 %+v", sample, got)
		}
	}
}

func TestFormatQuestionTypeContextRespectsBoundsAndSafety(t *testing.T) {
	if formatted := FormatQuestionTypeContext(QuestionTypeContext{}); formatted != "" {
		t.Fatalf("空上下文应返回空字符串，实际 %q", formatted)
	}

	formatted := FormatQuestionTypeContext(QuestionTypeContext{
		TypeName: "英语口语问答",
		Guidance: strings.Repeat("保持四六级自然口语表达与双语对照。", 30),
	})
	if formatted == "" {
		t.Fatal("有效题型上下文不应为空")
	}
	if len([]byte(formatted)) > maxQuestionTypeContextBytes {
		t.Fatalf("格式化文本超长: %d > %d", len([]byte(formatted)), maxQuestionTypeContextBytes)
	}
	for _, want := range []string{
		"【当前分段题型上下文】",
		"当前题型：英语口语问答",
		"以当前截图为准",
		"不得凭本上下文臆造截图中不存在的题目",
	} {
		if !strings.Contains(formatted, want) {
			t.Fatalf("格式化结果缺少 %q: %s", want, formatted)
		}
	}
}
