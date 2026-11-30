# Change 054 — 实施方案

## 涉及文件范围

- `frontend/src/components/RoundScreenshots.vue`：移除「放大」按钮和底部提示条，展开图片本身 `cursor: zoom-in` 并绑定 `@click="openPreview(image)"` 直接打开全屏灯箱预览（保留悬停视觉反馈与顶部「显示/隐藏截图」切换）。
- `frontend/src/components/ActionBar.vue`：仅保留 3 个轮次复制按钮与模型/耗时信息，补齐 `复制全文` 禁用态。
- `frontend/src/components/SolveView.vue`：
  - 将 `:model` 修复为 `round.model || settingsStore.settings.model`；
  - 在顶部 `.session-heading` 升级为清晰的分段操作栏：当前活动分段展示「导出题库」「结束本段」「开始下一套」（含 `questionBank.busy` 禁用态），只读浏览历史分段展示针对该分段的「继续此分段」「导出此分段」。
- `frontend/round_screenshots_regression_test.mjs`、`frontend/questionbank_history_regression_test.mjs`、`frontend/numbered_copy_regression_test.mjs`：同步更新契约断言并覆盖新修复点。
