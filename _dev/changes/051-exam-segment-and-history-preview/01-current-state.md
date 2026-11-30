# Change 051 — 现状快照

## 1. 左侧历史卡片预览字号不一致根因

- `frontend/src/stores/solution.js` `getRoundSummary(round)` 直接截取 `round.aiResponse.substring(0, 30).replace(/\n/g, ' ') + '...'`，保留了 `#`、`###`、`>`、`**` 等 Markdown 语法且在词中截断。
- `frontend/src/components/SolveView.vue` 第 24 行将其传入 `:previewHtml="solution.renderMarkdown(entry.summary)"`。
- `frontend/src/components/HistoryItem.vue` 第 12 行使用 `<div class="history-preview" v-html="previewHtml"></div>`，导致以 `#` 开头的答案被渲染成超大 `<h1>`、以 `###` 开头的渲染成 `<h3>`、半截 `**`/`>` 原样外露；同时 `.history-item` 设定 `max-height: 120px; overflow: visible;` 使放大后的标题文本溢出并压住 `.history-time`。

## 2. 笔试题库分段管理与导出体验现状

- `frontend/src/components/QuestionBankPanel.vue`：
  - 顶部当前分段副标题显示 `bank.status.session.company || bank.status.session.type || '未指定单位'`，忽略了 `session.name`，重命名当前套题后顶部仍显示 `综合`。
  - `.qb-actions` 仅有「导出本段…」「结束本段」「清空本段」，缺少「开始下一套」切换下一分段入口。
  - 历史分段卡片未对已保存 `exportDirectory` 的条目提供直达文件夹入口。
- `frontend/src/stores/questionbank.js`：
  - `confirmStartNextExam()` 成功后只调用 `refresh()`，若从分段管理面板触发，不会刷新 `sessions` 列表。
  - `renameSession()` 未同步更新 `solution.js` 当前实时会话标题。
- `frontend/src/components/NextExamConfirm.vue`：
  - `.next-exam-dialog` 仍使用半透明 `var(--surface-elevated)`。
- `frontend/src/components/QuestionBankExportModal.vue`：
  - 整理进行中只显示文字 `整理中 x/y`，缺少进度条和取消整理按钮。
- `pkg/questionbank/export.go`：
  - `normalizedExportName(value, session)` 在 `value == ""` 时只看 `session.Company`，未优先读取重命名后的 `session.Name`。
