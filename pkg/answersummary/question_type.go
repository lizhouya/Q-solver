package answersummary

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxQuestionTypeNameRunes     = 80
	maxQuestionTypeGuidanceRunes = 400
	maxQuestionTypeContextBytes  = 2 * 1024
)

// QuestionTypeContext holds the active question-type direction remembered within
// a single exam segment until a newer question-type screenshot supersedes it.
type QuestionTypeContext struct {
	TypeName string `json:"typeName,omitempty"`
	Guidance string `json:"guidance,omitempty"`
}

func (c QuestionTypeContext) IsEmpty() bool {
	return normalizeQuestionTypeName(c.TypeName) == ""
}

// ParseQuestionTypeContext extracts a segment question-type declaration from the
// model response body (outside fenced code blocks and before "## 最终答案汇总").
func ParseQuestionTypeContext(markdown string) (QuestionTypeContext, bool) {
	lines := markdownLines(markdown)
	if len(lines) == 0 {
		return QuestionTypeContext{}, false
	}

	var (
		fence  string
		result QuestionTypeContext
		found  bool
	)

	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") {
			fence = "```"
			continue
		}
		if strings.HasPrefix(trimmed, "~~~") {
			fence = "~~~"
			continue
		}
		if lines[i] == summaryHeading {
			break
		}

		rawType, ok := matchQuestionTypeField(lines[i], []string{"当前分段题型", "分段题型", "当前题型"})
		if !ok {
			continue
		}
		typeName := normalizeQuestionTypeName(rawType)
		if typeName == "" {
			continue
		}

		guidance := ""
		for j := i + 1; j < len(lines) && j <= i+4; j++ {
			nextTrimmed := strings.TrimSpace(lines[j])
			if nextTrimmed == "" || nextTrimmed == ">" {
				continue
			}
			if lines[j] == summaryHeading || strings.HasPrefix(nextTrimmed, "#") || strings.HasPrefix(nextTrimmed, "```") || strings.HasPrefix(nextTrimmed, "~~~") || isHorizontalRule(nextTrimmed) {
				break
			}
			if _, isNextType := matchQuestionTypeField(lines[j], []string{"当前分段题型", "分段题型", "当前题型"}); isNextType {
				break
			}
			if rawGuidance, okGuidance := matchQuestionTypeField(lines[j], []string{"作答要求", "答题要求", "答题方向", "作答方向"}); okGuidance {
				guidance = normalizeQuestionTypeGuidance(rawGuidance)
				i = j
				break
			}
			break
		}

		result = QuestionTypeContext{TypeName: typeName, Guidance: guidance}
		found = true
	}

	return result, found
}

// FormatQuestionTypeContext formats a safe, bounded prompt block injected into
// the current user message ahead of screenshots (never into system prompt).
func FormatQuestionTypeContext(ctx QuestionTypeContext) string {
	typeName := normalizeQuestionTypeName(ctx.TypeName)
	if typeName == "" {
		return ""
	}
	guidance := normalizeQuestionTypeGuidance(ctx.Guidance)

	for {
		formatted := buildQuestionTypeContextText(typeName, guidance)
		if len([]byte(formatted)) <= maxQuestionTypeContextBytes {
			return formatted
		}
		if guidance == "" {
			return ""
		}
		runes := []rune(guidance)
		if len(runes) <= 20 {
			guidance = ""
		} else {
			guidance = strings.TrimSpace(string(runes[:len(runes)-20]))
		}
	}
}

func buildQuestionTypeContextText(typeName, guidance string) string {
	var b strings.Builder
	b.WriteString("【当前分段题型上下文】\n")
	b.WriteString("以下为本分段此前已识别的题型与答题方向，仅在当前分段内持续生效：\n")
	b.WriteString("- 当前题型：")
	b.WriteString(typeName)
	b.WriteByte('\n')
	if guidance != "" {
		b.WriteString("- 答题方向：")
		b.WriteString(guidance)
		b.WriteByte('\n')
	}
	b.WriteString("请参照上述题型与答题方向解答当前截图中的题目；若当前截图出现新的题型说明、考试模块切换或明确不同的作答要求，以当前截图为准，并在回答开头输出更新后的“> **当前分段题型**：...”与“> **作答要求**：...”以覆盖旧题型。\n")
	b.WriteString("注意：仅依据当前截图内容作答，不得凭本上下文臆造截图中不存在的题目。")
	return b.String()
}

func matchQuestionTypeField(line string, labels []string) (string, bool) {
	cleaned := strings.TrimSpace(line)
	for strings.HasPrefix(cleaned, ">") {
		cleaned = strings.TrimSpace(strings.TrimPrefix(cleaned, ">"))
	}
	cleaned = strings.TrimSpace(strings.TrimLeft(cleaned, "-*+•"))
	if cleaned == "" {
		return "", false
	}

	for _, label := range labels {
		if value, ok := stripLabeledPrefix(cleaned, label); ok {
			return value, true
		}
	}
	return "", false
}

func stripLabeledPrefix(line, label string) (string, bool) {
	// Strip optional leading bold/italic markers before label.
	s := strings.TrimSpace(line)
	for _, marker := range []string{"**", "__"} {
		if strings.HasPrefix(s, marker) {
			s = strings.TrimSpace(strings.TrimPrefix(s, marker))
			break
		}
	}
	if !strings.HasPrefix(s, label) {
		return "", false
	}
	rest := strings.TrimSpace(strings.TrimPrefix(s, label))
	// Support "**Label**: value", "**Label:** value", and "Label: value" with full/half-width colon.
	for _, marker := range []string{"**", "__"} {
		if strings.HasPrefix(rest, marker) {
			rest = strings.TrimSpace(strings.TrimPrefix(rest, marker))
			break
		}
	}
	if strings.HasPrefix(rest, "：") {
		rest = strings.TrimPrefix(rest, "：")
	} else if strings.HasPrefix(rest, ":") {
		rest = strings.TrimPrefix(rest, ":")
	} else {
		return "", false
	}
	rest = strings.TrimSpace(rest)
	for _, marker := range []string{"**", "__"} {
		if strings.HasPrefix(rest, marker) {
			rest = strings.TrimSpace(strings.TrimPrefix(rest, marker))
			break
		}
	}
	return rest, true
}

func normalizeQuestionTypeName(value string) string {
	cleaned := sanitizeSingleLineValue(value, maxQuestionTypeNameRunes)
	if cleaned == "" {
		return ""
	}
	switch strings.ToLower(cleaned) {
	case "无", "暂无", "未知", "待核对", "无题型", "n/a", "none", "unknown", "-":
		return ""
	}
	if strings.Contains(cleaned, "待核对") {
		return ""
	}
	return cleaned
}

func normalizeQuestionTypeGuidance(value string) string {
	return sanitizeSingleLineValue(value, maxQuestionTypeGuidanceRunes)
}

func sanitizeSingleLineValue(value string, maxRunes int) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(value))
	prevSpace := false
	for _, r := range value {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			if !prevSpace {
				b.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		b.WriteRune(r)
		prevSpace = false
	}
	cleaned := strings.TrimSpace(b.String())
	cleaned = strings.Trim(cleaned, "`*")
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return ""
	}
	if utf8.RuneCountInString(cleaned) > maxRunes {
		runes := []rune(cleaned)
		cleaned = strings.TrimSpace(string(runes[:maxRunes]))
	}
	return cleaned
}

func isHorizontalRule(trimmed string) bool {
	if len(trimmed) < 3 {
		return false
	}
	ch := trimmed[0]
	if ch != '-' && ch != '*' && ch != '_' {
		return false
	}
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] != ch {
			return false
		}
	}
	return true
}
