# Change 051 — 实现过程记录

状态：实现与自动验证完成，候选版 EXE 已构建，待用户 GUI 实机验收（未提交、未晋升稳定版）

## 变更文件清单

### 1. 左侧「历史记录」卡片预览纯文本化与排版统一
- [`frontend/src/stores/solution.js`](../../../frontend/src/stores/solution.js)
  - 新增 `cleanPreviewLine` 与 `extractRoundPreviewText`，将回答中 `#`/`###`/`>`/`**`/`__`/`~~`/行内代码/代码块围栏/Markdown 链接/表格分隔线与竖线/HTML 标签清洗为规范纯文本；当存在实质内容时自动跳过 `作答要求：` 模板提示行，统一截断至 44 字符并保留兼容省略号；无文本时按状态给出 `正在解题…` / `本轮解题失败`。
  - 新增 `updateSessionName(sessionId, name)` 供题库面板重命名分段时同步刷新主解题界面会话标题。
- [`frontend/src/components/HistoryItem.vue`](../../../frontend/src/components/HistoryItem.vue)
  - 移除 `v-html="previewHtml"`，改为纯文本 `{{ previewText }}`（附 `:title="previewText"` 悬停查看完整预览）。
  - 将 `.history-item` 改为 `display: flex; flex-direction: column; gap: var(--sp-2); overflow: hidden;`，固定 `.history-preview` 为统一字号 `var(--text-sm)`、`var(--weight-medium)`、行高 `1.45`、2 行省略且自动断词，彻底消除超大标题与压住底部时间戳问题。
- [`frontend/src/components/SolveView.vue`](../../../frontend/src/components/SolveView.vue)
  - 移除对 `<HistoryItem>` 的 `:previewHtml="solution.renderMarkdown(entry.summary)"` 传递，避免无谓的 Markdown 渲染开销。

### 2. 套题分段管理闭环与导出体验升级
- [`frontend/src/components/QuestionBankPanel.vue`](../../../frontend/src/components/QuestionBankPanel.vue)
  - 顶部当前分段显示 `sessionTitle(bank.status.session)`（正确联动重命名后的套题名称），并在标题旁直接提供行内「重命名」入口。
  - `.qb-actions` 新增「**开始下一套**」按钮直连 `bank.requestStartNextExam`，与「导出本段…」「结束本段」「清空本段」组成完整套题生命周期控制闭环。
  - 分段详情元信息栏对已导出分段增加「打开导出文件夹」直达按钮。
- [`frontend/src/stores/questionbank.js`](../../../frontend/src/stores/questionbank.js)
  - `confirmStartNextExam()` 成功后，若题库面板正打开（`visible.value === true`），自动调用 `loadSessions()` 实时刷新最近分段列表。
  - `renameSession()` 成功后同步调用 `solution.updateSessionName?.(id, trimmed)`。
- [`frontend/src/components/NextExamConfirm.vue`](../../../frontend/src/components/NextExamConfirm.vue)
  - `.next-exam-dialog` 升级为实心背景 `var(--surface-popover)`，且 `z-index: calc(var(--z-modal) + 20)`（3020）确保从题库面板（1100）中触发时稳定浮于顶层。
- [`frontend/src/components/QuestionBankExportModal.vue`](../../../frontend/src/components/QuestionBankExportModal.vue)
  - 在模型整理中状态卡新增进度条与「取消整理」按钮，优化整套 Markdown 题库导出过程中的进度可见性与可控性。
- [`pkg/questionbank/export.go`](../../../pkg/questionbank/export.go)
  - `normalizedExportName` 在未显式传入名称时优先回退 `session.Name`（再回退 `session.Company`），确保重命名后的套题在任意导出路径下产出一致的 `<套题名>.md`。

### 3. 回归测试
- [`pkg/questionbank/manage_and_concurrent_test.go`](../../../pkg/questionbank/manage_and_concurrent_test.go)：新增 `TestNormalizedExportNamePrefersSessionName`。
- [`frontend/history_round_selection_regression_test.mjs`](../../../frontend/history_round_selection_regression_test.mjs)：验证 `#`/`###`/`>`/`**`/表格符号清洗、`作答要求` 跳过、`HistoryItem.vue` 无 `v-html` 且 `SolveView.vue` 无 `:previewHtml=`，以及 `updateSessionName`。
- [`frontend/questionbank_history_regression_test.mjs`](../../../frontend/questionbank_history_regression_test.mjs)：验证分段面板「开始下一套」触发与列表刷新、`sessionTitle` 顶部显示、`NextExamConfirm` 实心背景及 `QuestionBankExportModal` 进度条与取消按钮。
