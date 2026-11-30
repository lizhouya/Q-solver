# Change 051 — 实施方案

## 1. 涉及文件范围

- 后端：
  - `pkg/questionbank/export.go`（`normalizedExportName` 优先使用 `session.Name`）
  - `pkg/questionbank/manage_and_concurrent_test.go`（补充 `normalizedExportName` 优先使用重命名套题名测试）
- 前端：
  - `frontend/src/stores/solution.js`（新增结构化纯文本摘要提取 `extractRoundPreviewText` 与 `updateSessionName`）
  - `frontend/src/components/HistoryItem.vue`（移除 `v-html`，改为纯文本 + 统一字号/2 行截断 + 防溢出弹性布局）
  - `frontend/src/components/SolveView.vue`（移除向 `HistoryItem` 传递 `previewHtml`）
  - `frontend/src/stores/questionbank.js`（`confirmStartNextExam` 面板打开时刷新历史列表；`renameSession` 同步实时会话标题）
  - `frontend/src/components/QuestionBankPanel.vue`（当前套题标题改用 `sessionTitle` + 行内重命名 + 新增「开始下一套」按钮 + 历史已导出项「打开目录」）
  - `frontend/src/components/NextExamConfirm.vue`（实心 `var(--surface-popover)` 背景）
  - `frontend/src/components/QuestionBankExportModal.vue`（补充整理进度条与取消整理入口、强化整套 Markdown 题库导出说明）
  - `frontend/history_round_selection_regression_test.mjs` & `frontend/questionbank_history_regression_test.mjs`（补充纯文本摘要去 Markdown 符号、无 `v-html`、分段面板「开始下一套」与实时列表刷新回归）

## 2. 风险与回滚预案

- 风险 1：既有 `history_round_selection_regression_test.mjs` 第 79 行断言纯文本短答案 `'第一轮答案'` 的 `summary` 为 `'第一轮答案...'`。
  - 缓解：保留非空摘要末尾 `...` 约定（仅对空白/状态占位文案除外），并新增覆盖 `#`/`###`/`>`/`**`/表格/代码块/题型前缀的回归测试。
- 风险 2：既有 `questionbank_history_regression_test.mjs` 断言 `confirmStartNextExam` 在面板关闭时仅调用 1 次 `getQuestionBankStatus` 且不额外触发无效副作用。
  - 缓解：仅在 `visible.value === true` 时调用 `await loadSessions()`。
- 回滚：见 `05-rollback.md`，所有改动局限在上述明确文件内，可按文件独立回退且不影响本地已有题库数据与稳定版 `build/bin/Q-Solver.exe`。
