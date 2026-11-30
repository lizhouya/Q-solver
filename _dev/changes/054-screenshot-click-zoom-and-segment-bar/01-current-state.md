# Change 054 — 现状快照与漏洞审计

1. `RoundScreenshots.vue` 在每个截图卡片内放置了「放大」按钮和图片下方「点击放大查看清晰原图」按钮，点击图片本体反而触发收起，操作冗余且不直观。
2. `ActionBar.vue` 将轮次复制按钮与分段级按钮（`导出题库`、`结束本段`、`开始下一套`）混排在答案最底部，长答案需要滚到底部才能操作分段，且审计发现 4 处细节漏洞：
   - `ActionBar.vue` 中「复制全文」缺少 `:disabled="!content || copying"` 保护；
   - `SolveView.vue` 传给 `ActionBar` 的 `:model` 固定取 `settingsStore.settings.model`，浏览由其他模型生成的历史轮次时显示错位；
   - `开始下一套` 按钮仅判断 `nextExamPending || nextExamSubmitting`，未在 `questionBank.busy`（整理/导出中）禁用；
   - 当用户只读浏览历史旧分段（`isWritable === false`）时，底部的 `导出题库` / `结束本段` / `开始下一套` 仍指向后台当前段而非所看分段。
