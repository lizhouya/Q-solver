# 现状快照 — 01

## 1. 涉及文件清单

| 文件 | 当前职责摘要 | 关键符号 / 行号 | 备注 |
|---|---|---|---|
| `pkg/answersummary/types.go` & `numbering.go` | 结构化答案摘要与分段编号上下文格式化 | `NumberingContext`, `FormatNumberingContext()` | 已形成分段轻文本上下文注入范式，目前仅含题号，无题型上下文 |
| `pkg/questionbank/types.go` | 分段 `Session` 与轮次 `Record` 数据模型 | `Record` (L77-91), `Session` (L93-110) | `currentSessionVersion = 2`，`Record` 尚无题型上下文持久化字段 |
| `pkg/questionbank/store.go` & `continuation.go` | 分段生命周期（Begin/Restart/Split/SealForNext/Delete/Activate）与完成保存 | `RestartRecord()` (L362), `FinishWithConversationResult()` (L230), `CurrentNumberingContext()` (L285) | 已按 `excludeRecordID` 顺序扫描分段记录，天然支持重试排除与分段隔离 |
| `pkg/solution/solution.go` | 拼装 system + history + 当前 user multipart 并调用 LLM | `Request` (L24-28), `Solve()` (L115-165) | 当前仅在 `userParts` 图片前注入 `NumberingContext` |
| `pkg/domain/prompts.go` | 全局系统行为与场景提示词 | `GetSystemBehaviorPrompt()`, `promptMap["gen-speed"]` | 尚未定义题型说明页确认规则与分段题型继承/覆盖协议 |
| `app/app.go` & `app/solve.go` | App 状态、锁边界与解题主流程 | `conversationMu`, `conversationEpoch`, `solveInternal()` (L368-461) | 在 `solveInternal` 中从 `capture.store.CurrentNumberingContext` 读取分段上下文并传入 `solution.Request` |
| `app/questionbank.go` / `questionbank_continuation.go` / `questionbank_next_exam.go` | 结束本段、清空本段、继续历史分段、开始下一套笔试 | `SplitQuestionBankSegment()`, `DiscardQuestionBankSegment()`, `ContinueQuestionBankSession()`, `StartNextExam()` | 管理分段切换与清理边界 |
| `frontend/src/components/SolveView.vue` | 桌面主解题视图与会话标题栏 | `.session-heading` (L63-66) | 目前仅显示分段名称与可写/只读状态，未展示当前分段激活的题型记忆 |

## 2. 关键代码现状

- `app/solve.go` L414-419：
  ```go
  req := solution.Request{Config: cfg, Screenshots: run.screenshots}
  if capture.store != nil && capture.recordID != "" {
      req.NumberingContext = capture.store.CurrentNumberingContext(capture.recordID)
  }
  ```
- `pkg/questionbank/continuation.go` L285-328：`CurrentNumberingContext(excludeRecordID)` 按记录顺序扫描 `s.current.Records` 并在 `excludeRecordID` 处截断，仅消费 `Completed` 记录。
- `app/questionbank.go` L533-550：`SplitQuestionBankSegment()` 调用 `b.store.Split()` 将当前分段置为 `Ended`，下一轮 `BeginWithContext` 自动懒创建全新分段。

## 3. 相关配置与工作区基线

- 当前分支：`dev/qsolver-custom`。
- 工作区当前叠加包含未提交的 Change 044 改动（`044-bilingual-adaptive-layout`），Change 045 与其共享 `pkg/domain/prompts.go`、`frontend/src/utils/bilingual-markdown.js`、`frontend/src/components/SolveView.vue`，后续需在提交边界中清楚区分或按用户授权处理。
- `go.mod`、`go.sum`、`frontend/package.json`、`frontend/wailsjs/**` 均未改动。
