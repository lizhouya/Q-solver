# Change 058 — 现状快照

## 1. 分段重命名与元信息编辑链路

- `frontend/src/components/QuestionBankPanel.vue`：当前仅提供单输入框行内「重命名」，调用 `bank.renameSession(id, name)` → `api.renameQuestionBankSession(id, name)` → `app.RenameQuestionBankSession` → `store.RenameSession(id, name)`。
- `pkg/questionbank/history.go` 的 `UpdateSessionMetadata` 仅在导出流程被调用，且限制 `session.State` 必须为 `Ended` 或 `Exported`，无法用于编辑 `Active` / `Paused` 分段的单位、出题方与题型。

## 2. 主界面分段信息展示链路

- `frontend/src/App.vue:4-5`：`!ui.hasStarted && solution.history.length === 0` 时渲染 `WelcomeView`，否则渲染 `SolveView`。
- `frontend/src/stores/solution.js:332-344`：`activateQuestionBankSession` 未将 `detail.company`、`detail.issuer`、`detail.type`、`detail.startedAt` 写入 `history` item。
- `frontend/src/components/SolveView.vue:36-64`：当所选分段为 0 次提交空分段时，`solution.historyEntries.length === 0`，直接命中 `<EmptyState />` 分支，导致 `.session-heading` 完全不渲染；且 `.session-heading` 即使渲染也未展示 `company` / `issuer` / `type` 笔试题元信息。

## 3. 残留 `active` 分段死锁链路

- `app/questionbank.go:184-189`：`loadQuestionBank()` 启动时遍历 `store.List()`，仅对第一条 `Active`/`Paused` 分段执行 `store.Open(session.ID)` 并立即 `break`，后续任何残留在磁盘上的 `Active` 分段不会被转为 `Paused`。
- `pkg/questionbank/continuation.go:173`：`ActivateHistoricalSession` 拒绝 `target.State == Active`。
- `app/questionbank.go:941-957`：`sealQuestionBankTargetLocked` 拒绝封存非当前段的 `Active`/`Paused` 分段。
- `frontend/src/components/QuestionBankPanel.vue:162,169,250,257` 与 `frontend/src/stores/questionbank.js:311`：仅对 `['ended', 'exported', 'paused']` 显示/允许「继续此分段」和「导出…」，导致非当前 `active` 分段彻底无法操作。

## 4. 工作区与构建产物基线

- 当前分支：`dev/qsolver-custom`（跟踪 `origin/dev/qsolver-custom`）。
- 存在 Change 055–057 未提交改动；`build/bin/Q-Solver.exe` 为 Change 054 稳定版，`build/bin/testing/current/Q-Solver-candidate-change057.exe` 为当前候选版。
