# Change 058 — 需求请求（segment-meta-and-active-recovery）

## 1. 背景与痛点

用户实测 `Q-Solver-candidate-change057.exe` 后反馈以下三个交互与状态问题：

1. **分段元信息无法在重命名处编辑**：题库面板中「重命名」只能修改分段名称（`name`），无法修改或补充「招聘单位」「出题方」「题目类型」；用户通过「开始下一套」或历史记录管理分段时，缺乏独立的分段信息编辑入口。
2. **选中分段后主界面缺少分段与笔试题信息**：
   - 首次进入软件时保持主窗口欢迎界面（`WelcomeView`）不变；
   - 但当用户在题库面板选择了某一分段（尤其是 `0 次提交` 的已登记空分段）进入主界面时，因 `SolveView` 在 `historyEntries.length === 0` 时直接渲染 `EmptyState` 而跳过了 `.session-heading`，导致看不到当前已选中的分段名称、单位、出题方、题型与分段操作栏；
   - 即使是有历史记录的分段，`.session-heading` 也只展示了名称与状态标签，未展示分段的单位、出题方、题型等笔试题元信息。
3. **部分历史分段（如「华为销服_英语」）显示 `记录中` 且无法继续或导出**：
   - 导出后的分段正常应处于 `exported` 状态并允许再次「继续此分段」；
   - 当磁盘上残留非当前段的 `active`（`记录中`）分段，或后台当前段已处于 `active` 但用户希望从列表将其恢复到主界面时：启动加载 `loadQuestionBank()` 仅将列表首条活跃段 `Open` 为 `paused`，其余残留 `active` 段保持死锁；同时前后端均只允许 `ended / exported / paused` 执行继续与导出，且非当前 `paused/active` 段封存会被 `sealQuestionBankTargetLocked` 拒绝，导致这类分段既不能继续、也不能导出。

## 2. 目标

1. **分段信息完整编辑（名称 + 招聘单位 + 出题方 + 题目类型）**：
   - 后端新增 `Store.UpdateSessionInfo` 与 `App.UpdateQuestionBankSessionInfo`（保留原 `RenameQuestionBankSession` 向后兼容），支持对 `active / paused / ended / exported` 分段更新名称、单位、出题方与题型并立即原子落盘，拒绝 `discarded`。
   - 前端在题库面板（当前分段、最近 20 个分段列表、独立分段详情窗口）及主界面分段栏提供统一的「编辑信息」入口，保存后联动刷新题库列表、详情窗口、主界面分段栏及导出草稿。
2. **主界面分段与笔试题信息始终可见（同时保持首次进入的欢迎界面）**：
   - 首次启动未选择分段、未开始解题时，继续展示 `WelcomeView`。
   - 一旦选择了某一分段（包括 `0 次提交` 的空分段）或开始解题进入 `SolveView`，右侧面板顶部始终渲染分段信息栏（`.session-heading`）：完整显示分段名称、招聘单位、出题方、题目类型、题型记忆、状态标签与分段操作按钮；空分段状态下同时在 `EmptyState` 中给出当前目标分段的温和提示。
3. **彻底修复残留 `active` 分段无法继续/导出的状态死锁**：
   - 启动加载 `loadQuestionBank()` 在打开当前分段后自动调用 `Store.NormalizeOrphanActiveSessions()`，将除当前已打开分段外的历史残留 `active` 分段安全归位为 `paused`（残留 `running` 记录转为 `interrupted`），根除多 `active` 并存。
   - `Store.ActivateHistoricalSession(id)` 允许安全激活非 `discarded` 的任意分段（含孤儿 `active` 分段及重新载入当前 `active` 分段），仍严格校验无 `running` 记录、无未落盘 `dirty` 状态、并原子暂停原活动段。
   - `Store.SealSession(id)` 支持安全封存非当前的 `paused / active` 分段（不动当前 `s.current`），修复非当前暂停/残留活跃段直接点「导出…」失败的隐患。
   - 前端题库列表与详情窗口对所有非 `discarded` 分段正确提供「继续此分段」与（有记录时的）「导出… / 重新导出…」操作。

## 3. 允许修改的文件范围

- 后端：`pkg/questionbank/store.go`、`pkg/questionbank/continuation.go`、`app/questionbank.go`、`app/questionbank_manage.go`
- 后端测试：`pkg/questionbank/continuation_test.go`、`pkg/questionbank/manage_and_concurrent_test.go`、`app/questionbank_manage_test.go`、`app/questionbank_continuation_test.go`
- 前端：`frontend/src/services/api.js`、`frontend/src/stores/solution.js`、`frontend/src/stores/questionbank.js`、`frontend/src/components/QuestionBankPanel.vue`、`frontend/src/components/SolveView.vue`、`frontend/src/components/EmptyState.vue`、`frontend/src/components/Icon.vue`
- 前端回归测试：`frontend/questionbank_history_regression_test.mjs`、`frontend/questionbank_continuation_regression_test.mjs`、`frontend/history_round_selection_regression_test.mjs`
- 治理档案：`_dev/changes/058-segment-meta-and-active-recovery/*`、`_dev/changes/INDEX.md`

## 4. 验收标准

- [ ] 题库面板（当前分段、历史列表、详情弹窗）及主界面分段栏支持编辑名称、招聘单位、出题方与题目类型，落盘后重启不丢失且导出弹窗自动复用。
- [ ] 首次进入保持 `WelcomeView`；选择空分段或有记录分段后，`SolveView` 顶部均清晰展示分段名称、单位、出题方、题型、状态与操作栏。
- [ ] 导出后的分段（`exported`）以及历史残留 `active` 分段均能正常「继续此分段」与「导出… / 重新导出…」；启动时孤儿 `active` 自动归一化为 `paused`；`discarded` 仍永久只读。
- [ ] 全量前端回归、`web_dom_test.mjs`、Vite 构建、`go test ./... -count=1`、`go vet`、`go build`、`go mod verify`、`git diff --check` 全部通过；构建候选版 `build/bin/testing/current/Q-Solver-candidate-change058.exe`（不覆盖稳定版 `build/bin/Q-Solver.exe`，不提交、不推送）。
