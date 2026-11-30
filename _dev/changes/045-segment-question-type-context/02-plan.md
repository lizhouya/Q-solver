# 实施方案 — 02

## 1. 方案概述

复用与 `NumberingContext` 完全对称的分段级轻量上下文架构，实现“同一分段内题型截图持续影响后续答题、新题型截图自动覆盖、不同分段严格隔离”的能力，且**不依赖 `KeepContext` 开关、零额外模型调用、零依赖升级、零 Wails bindings 改动**：

1. **协议与解析层（`pkg/answersummary/question_type.go`）**：定义 `QuestionTypeContext{TypeName, Guidance}`，提供确定性解析函数 `ParseQuestionTypeContext(markdown)`（从回答正文开头提取 `> **当前分段题型**：...` 与 `> **作答要求**：...`，跳过代码块及 `## 最终答案汇总` 之后，过滤无效值并限长）和发送侧格式化函数 `FormatQuestionTypeContext(ctx)`。
2. **分段持久与派生层（`pkg/questionbank`）**：在 `Record` 新增可选字段 `QuestionType *answersummary.QuestionTypeContext`（`omitempty`，保持 version 2 兼容）；`FinishWithConversationResult` 在完成保存时自动解析并写入本轮 `QuestionType`；`RestartRecord` 清空该字段；新增 `Store.CurrentQuestionTypeContext(excludeRecordID)` 顺序扫描本分段已完成记录，返回最近一次有效题型（旧记录回退解析 `record.Answer`）。
3. **解题注入层（`pkg/solution/solution.go` + `app/`）**：`solution.Request` 新增 `QuestionTypeContext`，非空时以独立 text part 注入当前 `user` message 的图片之前（绝不进入 system）；`app/solve.go` 有题库时直接取 `capture.store.CurrentQuestionTypeContext(capture.recordID)`，无题库时使用受 `conversationMu` + `conversationEpoch` 保护的轻量内存兜底 `fallbackQuestionType`，并在 `Split` / `Discard` / `StartNextExam` / `Continue` 分段切换边界全部重置。
4. **提示词层（`pkg/domain/prompts.go`）**：新增 `<SegmentQuestionTypeRules>` 与 `gen-speed` 适配约束，规范模型识别题型说明页、确认记住题型且不编造假题、后续同题型沿用方向、新题型出现时覆盖更新，并保证 `## 最终答案汇总` 表格之后不出现任何内容。
5. **桌面 UI 轻量展示（`frontend/src/utils/bilingual-markdown.js` + `SolveView.vue`）**：纯前端从当前会话的已完成轮次提取最新题型名称与作答要求，在 `.session-heading` 展示“题型记忆”胶囊标签，帮助用户在切换/续接分段或截完题型说明页后一眼确认生效状态。

## 2. 分步实施计划

| 步骤 | 操作 | 涉及文件 | 预期产出 | 完成标志 |
|---|---|---|---|---|
| 1 | 实现 `QuestionTypeContext` 解析与安全格式化及单测 | `pkg/answersummary/question_type.go`, `pkg/answersummary/question_type_test.go` | 确定性提取、防注入限长、跳过代码块与汇总后内容 | `go test ./pkg/answersummary -count=1` PASS |
| 2 | 扩展 `questionbank.Record` 与 `Store.CurrentQuestionTypeContext` 及隔离测试 | `pkg/questionbank/types.go`, `store.go`, `continuation.go`, `question_type_test.go` | 继承、覆盖、重试排除、封段/清空/续接隔离全覆盖 | `go test ./pkg/questionbank -count=1` PASS |
| 3 | 扩展 `solution.Request` 注入与 `app/` 串联及端到端测试 | `pkg/solution/solution.go`, `solution_test.go`, `app/app.go`, `app/solve.go`, `app/questionbank*.go`, `app/solve_persistence_test.go` | 有/无题库均生效，零额外模型调用，跨分段隔离 | `go test ./pkg/solution ./app -count=1` PASS |
| 4 | 更新系统提示词 `<SegmentQuestionTypeRules>` 与 `gen-speed` 及契约测试 | `pkg/domain/prompts.go`, `pkg/domain/prompts_test.go` | 说明页不伪造题、同分段沿用、新题型覆盖 | `go test ./pkg/domain -count=1` PASS |
| 5 | 桌面端增加“题型记忆”徽章提取与展示及回归测试 | `frontend/src/utils/bilingual-markdown.js`, `frontend/src/components/SolveView.vue`, `frontend/bilingual_layout_regression_test.mjs` | 主界面直观显示当前分段激活题型 | 前端 20 份回归测试与 Vite build PASS |
| 6 | 全量门禁复验并更新 Change 045 档案与 `INDEX.md` | 测试/构建与 `_dev/**` | 全量自动验证通过、记录真实清晰 | 无越界改动、保持待提交状态 |

## 3. 涉及业务源码的改动清单

允许修改 / 新增：

- `pkg/answersummary/question_type.go`（新增）
- `pkg/answersummary/question_type_test.go`（新增）
- `pkg/questionbank/types.go`、`pkg/questionbank/store.go`、`pkg/questionbank/continuation.go`
- `pkg/questionbank/question_type_test.go`（新增）
- `pkg/solution/solution.go`、`pkg/solution/solution_test.go`
- `pkg/domain/prompts.go`、`pkg/domain/prompts_test.go`
- `app/app.go`、`app/solve.go`、`app/questionbank.go`、`app/questionbank_continuation.go`、`app/questionbank_next_exam.go`、`app/solve_persistence_test.go`
- `frontend/src/utils/bilingual-markdown.js`、`frontend/src/components/SolveView.vue`、`frontend/bilingual_layout_regression_test.mjs`

禁止越界修改：

- `go.mod`、`go.sum`、`frontend/package.json`、`frontend/package-lock.json`、`frontend/wailsjs/**`、`wails.json`。
- `build/bin/Q-Solver.exe` 及 `build/bin/releases/**`。
- 用户个人配置文件与历史 Change 档案。

## 4. 测试与验证计划

1. `go test ./pkg/answersummary ./pkg/questionbank ./pkg/solution ./pkg/domain ./app -count=1 -v`（聚焦测试）
2. `node frontend/bilingual_layout_regression_test.mjs` 与全部 `frontend/*_test.mjs`
3. `node pkg/mobile/web_dom_test.mjs`
4. `npm --prefix frontend run build`
5. `go test ./... -count=1`、`go vet ./...`、`go build ./...`、`go mod verify`
6. `git diff --check` 与 `git status --short`

## 5. 回滚预案

采用定向还原上述清单内文件并删除新增测试/模块文件；`Record.QuestionType` 使用 `omitempty`，回滚后历史 `session.json` 仍完全可读，无数据迁移风险。

## 6. 风险与对策

| 风险 | 影响 | 对策 |
|---|---|---|
| 模型把 `当前分段题型` 块误写到 `## 最终答案汇总` 之后 | 破坏 `answersummary.Parse` 表格解析 | 提示词明确限定仅可出现在回答开头且汇总表后禁输出任何内容；解析器也在 `## 最终答案汇总` 处截止 |
| 模型凭注入的题型上下文编造截图中不存在的题目 | 出现幻觉题 | 注入文本与提示词双重声明“仅依据当前截图作答，不得凭上下文臆造题目” |
| `SplitQuestionBankSegment` 与其他锁交互引发死锁 | 结束本段卡死 | 严格遵循全项目统一锁顺序 `conversationMu -> questionBank.mu -> Store`，不在持锁状态下调用事件通知 |
| 历史分段续接后残留上一分段题型 | 跨分段污染 | 有题库时完全由目标分段 `Store.CurrentQuestionTypeContext` 实时派生；无题库兜底在任何分段切换边界一律清零 |
