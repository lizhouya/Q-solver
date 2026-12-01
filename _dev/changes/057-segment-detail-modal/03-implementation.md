# Change 057 — 实现记录

1. `frontend/src/components/QuestionBankPanel.vue`：
   - 将分段详情从 `.qb-body` 底部抽离为独立居中浏览窗口 `.qb-detail-overlay`（`z-index: 2100`）/ `.qb-detail-dialog`（宽 `min(820px, 94vw)`，高 `88vh`，实底 `var(--surface-popover)`，头部固定、内容区 `.qb-detail-body` 独立滚动）。
   - 详情窗顶部直接提供当前查看分段的「继续此分段」「导出…/重新导出…」「打开导出文件夹」与关闭按钮；切换分段时详情滚动条自动回顶并聚焦弹窗。
   - 详情窗内已加载截图支持左键点击打开放大灯箱 `.qb-detail-lightbox`（`z-index: 2200`，点击遮罩或按 `Esc` 优先关闭灯箱）。
   - 分层处理 `Esc` 键与遮罩点击：灯箱 → 详情窗口（返回题库面板且保持列表原滚动位置）→ 题库主面板；全程保持无 `v-html`。
2. `frontend/questionbank_history_regression_test.mjs`：
   - 更新静态断言覆盖独立详情弹窗（`qb-detail-overlay`、`qb-detail-dialog`、`closeDetailModal`、`detailLightboxSrc`、`detailPanel.value?.focus`）。
