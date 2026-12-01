# Change 058 — 实施方案

## 1. 后端改造

1. **`pkg/questionbank/store.go`**：
   - 新增 `UpdateSessionInfo(id string, meta NextSegmentMeta) (SessionInfo, error)`：校验 `id`、`name`（去 `.md`/`.MD`，非空，四字段各 <= 120 字），拒绝 `Discarded`，更新 `Name / Company / Issuer / Type`（空 `Type` 规范回 `"综合"`，设置 `NameCustomized = true`）并原子落盘；如为 `s.current` 同步更新内存。
   - 新增 `NormalizeOrphanActiveSessions() error`：扫描所有分段目录，把除 `s.current.ID` 外所有 `State == Active` 的分段安全转为 `Paused`（若含残留 `Running` 记录一并标为 `Interrupted`）并原子落盘。
   - 新增 `SealSession(id string) (string, error)`：若 `id` 为当前段则复用 `sealCurrentLocked()`；若为非当前段的 `Active`/`Paused` 且无 `Running` 记录、存在提交记录，则原子封存为 `Ended` 并落盘（不动 `s.current`）；若已是 `Ended`/`Exported` 则幂等返回。
2. **`pkg/questionbank/continuation.go`**：
   - `ActivateHistoricalSession(id)` 放行 `Active`（仍严格拒绝 `Discarded`、拒绝 `hasRunningRecord(previous/target)`、拒绝 `s.dirty`）：
     - 若 `previous != nil && previous.ID == id`：确认 `Active` 并在状态变化时落盘，返回当前分段详情（用于把后台当前活跃段安全载入主界面）。
     - 若 `previous != nil && previous.ID != id`：先暂停原 `Active` 段，再激活目标段并落盘。
3. **`app/questionbank.go` & `app/questionbank_manage.go`**：
   - `loadQuestionBank()` 打开最新活跃段后调用 `store.NormalizeOrphanActiveSessions()`。
   - `sealQuestionBankTargetLocked()` 改用 `b.store.SealSession(snapshot.ID)`。
   - 新增 Wails 方法 `UpdateQuestionBankSessionInfo(id string, meta questionbank.NextSegmentMeta) (questionbank.SessionInfo, error)`，保留 `RenameQuestionBankSession` 兼容旧接口。

## 2. 前端改造

1. **`frontend/src/services/api.js`**：
   - 新增 `updateQuestionBankSessionInfo: (id, meta) => callApp('UpdateQuestionBankSessionInfo', id, meta)`（走动态 bridge，不修改受保护的 `frontend/wailsjs`）。
2. **`frontend/src/stores/solution.js`**：
   - `activateQuestionBankSession(continuation)` 写入 `company`、`issuer`、`type`、`startedAt`、`count`。
   - 新增 `updateSessionMeta(sessionId, meta)`，同步更新 `history` 中匹配分段的 `name / company / issuer / type`，保留 `updateSessionName` 兼容。
3. **`frontend/src/stores/questionbank.js`**：
   - `continueSession(id)` 允许状态 `['ended', 'exported', 'paused', 'active']`（继续拒绝 `discarded`）。
   - 新增 `updateSessionInfo(id, meta)`，成功后同步 `solution.updateSessionMeta` 并刷新详情弹窗（若正打开该分段）。
4. **`frontend/src/components/QuestionBankPanel.vue`**：
   - 将「重命名」升级为「编辑信息」，支持编辑名称、招聘单位、出题方、题目类型（在当前分段、最近 20 个分段列表、独立详情弹窗三处均可直接编辑）。
   - 列表项补充紧凑的单位/出题方/题型展示标签。
   - `canContinueSession` / `canExportSession` 覆盖 `['ended', 'exported', 'paused', 'active']`（排除 `discarded`），彻底解决残留 `active` 或后台当前段无法继续/导出的问题。
5. **`frontend/src/components/SolveView.vue` & `EmptyState.vue`**：
   - 首次进入保持 `WelcomeView` 不变。
   - 将 `.session-heading` 提升至 `.right-panel` 顶部（位于 `EmptyState` / `ErrorView` / `LoadingView` / `#content` 之上），确保选中的空分段与有记录分段均稳定显示分段名称、招聘单位、出题方、题目类型、提交数、题型记忆、状态标签与操作栏（含快捷「编辑信息」行内编辑）。
   - `EmptyState.vue` 接收可选的分段名称/元信息提示，选中空分段时明确告知“下一次截图解题将直接写入本分段”。

## 3. 测试与构建

- 补充 Go 单测（`UpdateSessionInfo`、`NormalizeOrphanActiveSessions`、`SealSession`、激活孤儿 `Active` 与当前 `Active`、App 层 `UpdateQuestionBankSessionInfo`）及前端回归测试。
- 执行全量前端回归、`web_dom_test.mjs`、Vite 构建、`go test ./... -count=1`、`go vet`、`go build`、`go mod verify`、`git diff --check` 与候选版 `build/bin/testing/current/Q-Solver-candidate-change058.exe` 构建（前序 `change057` 候选归档至 `archive/transient/`，不修改稳定版 `build/bin/Q-Solver.exe`，不提交不推送）。
