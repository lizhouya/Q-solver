# Change 054 — 实现过程记录

状态：实现与自动验证完成，候选版 EXE 已构建，待用户 GUI 实机验收（未提交、未晋升稳定版）

## 变更文件清单

1. [`frontend/src/components/RoundScreenshots.vue`](../../../frontend/src/components/RoundScreenshots.vue)
   - 移除卡片右上角「放大」按钮与图片下方「点击放大查看清晰原图」按钮；
   - 展开缩略图按钮绑定 `@click="openPreview(image)"`，配 `cursor: zoom-in` 与微亮边框悬停反馈，鼠标悬停图片区域左键点击即全屏放大查看，收起统一由顶部「隐藏截图（N）」负责。
2. [`frontend/src/components/ActionBar.vue`](../../../frontend/src/components/ActionBar.vue)
   - 精简为纯轮次级操作栏：仅保留「复制题号＋答案」「复制答案」「复制全文」及右侧模型/耗时元信息；
   - 修复「复制全文」缺少 `:disabled="!content || copying"` 保护并完善无汇总时的悬停提示文案。
3. [`frontend/src/components/SolveView.vue`](../../../frontend/src/components/SolveView.vue)
   - 将「导出题库」「结束本段」「开始下一套」迁至顶部 `.session-heading` 当前分段标题栏右侧，无需滚动到底部即可随手操作当前分段；
   - 修复 3 处漏洞：① `ActionBar` 的 `:model` 改为 `round.model || settingsStore.settings.model`，浏览历史轮次时准确显示实际生成模型；②「开始下一套」补充 `questionBank.busy` 禁用态防止整理/导出中误点；③ 只读浏览历史分段（`isWritable === false`）时改为展示针对该分段的「继续此分段」「导出此分段」，杜绝误操作后台当前段。
4. [`frontend/src/components/HistoryItem.vue`](../../../frontend/src/components/HistoryItem.vue)
   - 将卡片右上角三点按钮直接替换为单个垃圾桶图标按钮，移除下拉菜单与「导出此会话为图片 / 删除此会话」，点击垃圾桶或右键卡片直接触发行内「删除第 N 轮？」二次确认。
5. [`frontend/round_screenshots_regression_test.mjs`](../../../frontend/round_screenshots_regression_test.mjs)、[`frontend/questionbank_history_regression_test.mjs`](../../../frontend/questionbank_history_regression_test.mjs)、[`frontend/numbered_copy_regression_test.mjs`](../../../frontend/numbered_copy_regression_test.mjs)、[`frontend/history_round_selection_regression_test.mjs`](../../../frontend/history_round_selection_regression_test.mjs)：同步更新并新增回归断言。
