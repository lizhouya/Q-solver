# 现状快照 — 01

- `pkg/domain/prompts.go` L182–184：要求识别原始选项字母，否则写“待核对”，未定义无显式字母选项的默认顺位规则。
- `pkg/domain/prompts.go` L270–272（`gen-speed`）：同上。
- `pkg/answersummary/parser.go` L132–158：`normalizeChoice` 要求单选/多选汇总列为 `A-Z` 大写字母。
