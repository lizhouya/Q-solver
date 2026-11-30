# 现状快照 — 01

## 1. 涉及文件清单

| 文件 | 当前职责摘要 | 关键行 / 符号 | 备注 |
|---|---|---|---|
| `app/questionbank_continuation.go` | 历史分段切换、恢复模型上下文与返回分段详情 | `ContinueQuestionBankSession()` (L21-98) | 切换成功后仅返回 `QuestionBankContinuation` 给桌面前端，未同步推送给 Mobile Bridge |
| `app/mobile.go` | Mobile 路由决策、Bridge 广播与复位 | `decideRoute()` (L394-406), `mobileBridgeForUse()` (L107-111) | 具备现成的 `Bridge.Reset()` 与 `Bridge.Publish("solution", ...)` 能力 |
| `app/questionbank_continuation_test.go` | 分段续接单元测试 | 全文 | 覆盖续接状态切换、上下文恢复与回滚 |

## 2. 基线状态

- 当前分支：`dev/qsolver-custom`，工作区叠加未提交的 Change 044 与 Change 045。
- 根目录稳定版 `build/bin/Q-Solver.exe` 未改动；`build/bin/testing/current/` 含上一轮候选 `Q-Solver-candidate-change045.exe`。
