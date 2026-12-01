# Change 057 — 现状快照

- 分支：`dev/qsolver-custom`，工作区包含未提交的 Change 055、056 预期改动。
- 现状代码：`frontend/src/components/QuestionBankPanel.vue` 中 `<section v-if="bank.selectedSessionId" ref="detailPanel" class="qb-section qb-detail">` 内嵌于 `.qb-body` 最底部，点击列表项后依赖 `detailPanel.value?.scrollIntoView` 滚至底部查看。
- 现有弹窗层级：`.qb-overlay` 为 `z-index: 1100`，`QuestionBankExportModal.vue` 的 `.qb-export-overlay` 为 `z-index: 3200`。
