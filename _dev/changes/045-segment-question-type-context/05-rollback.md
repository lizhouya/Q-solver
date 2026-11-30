# 回滚预案 05

## 回滚策略

- [x] **B. 定向还原**：恢复 `pkg/questionbank/types.go`、`pkg/questionbank/store.go`、`pkg/questionbank/continuation.go`、`pkg/solution/solution.go`、`pkg/solution/solution_test.go`、`pkg/domain/prompts.go`、`pkg/domain/prompts_test.go`、`app/app.go`、`app/solve.go`、`app/questionbank.go`、`app/questionbank_continuation.go`、`app/questionbank_next_exam.go`、`app/solve_persistence_test.go`、`frontend/src/utils/bilingual-markdown.js`、`frontend/src/components/SolveView.vue`、`frontend/bilingual_layout_regression_test.mjs`，并删除新增的 `pkg/answersummary/question_type.go`、`pkg/answersummary/question_type_test.go`、`pkg/questionbank/question_type_test.go`。
- [ ] **D. Git 级回滚**：若未来已授权提交，经明确授权后执行 `git revert`。

## 回滚触发条件

1. 分段题型上下文导致跨分段污染或破坏既有 `NumberingContext` / `answersummary.Parse` / `KeepContext` 行为。
2. 任意自动化测试或构建失败且无法修复。

## 实际回滚记录（如发生）

| 时间 | 触发原因 | 采用策略 | 结果 | 后续行动 |
|---|---|---|---|---|
| （未发生） | - | - | - | - |
