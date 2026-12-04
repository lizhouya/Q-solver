# 实施方案 — 02

1. 修改 `pkg/domain/prompts.go`：在 `<QuestionAnsweringRules>` 新增无标号选项从上到下默认顺位为 `A/B/C/D...`（对应第 1/2/3/4... 项）的 `<Rule>`，并在 `gen-speed` 同步补充英文规则。
2. 修改 `pkg/domain/prompts_test.go`：新增 `TestSystemBehaviorPromptUnlabelledChoiceOrderContract` 与 `gen-speed` 断言。
3. 运行测试并重编候选 EXE。
