# Change 053 — 实现过程记录

状态：实现与自动验证完成，候选版 EXE 已构建，待用户 GUI 实机验收（未提交、未晋升稳定版）

## 变更文件清单

### 后端
1. [`pkg/questionbank/store.go`](../../../pkg/questionbank/store.go)
   - 新增 `DeleteRecord(sessionID, recordID string) (SessionInfo, error)`：支持删除当前或历史分段中的单条非运行中记录，同步剔除 `Conversation.Turns` 中对应引用，原子落盘 `session.json` 后再清理无引用的截图文件。
2. [`app/questionbank_manage.go`](../../../app/questionbank_manage.go)
   - 新增 `DeleteQuestionBankRecord(sessionID, recordID string, confirmed bool)`：要求显式确认、无在途解题/整理任务，若属于当前活动分段则同步重建模型上下文并广播状态更新。

### 前端
3. [`frontend/src/services/api.js`](../../../frontend/src/services/api.js)：新增 `deleteQuestionBankRecord(sessionId, recordId, confirmed)`。
4. [`frontend/src/stores/solution.js`](../../../frontend/src/stores/solution.js)：新增 `removeRound` / `removeRoundById`，仅移除目标轮次并平滑选中同会话相邻轮次。
5. [`frontend/src/stores/questionbank.js`](../../../frontend/src/stores/questionbank.js)：新增 `deleteRecord(sessionId, recordId, confirmed)`，联动删除后端记录、实时历史轮次并刷新详情。
6. [`frontend/src/components/HistoryItem.vue`](../../../frontend/src/components/HistoryItem.vue) & [`frontend/src/components/SolveView.vue`](../../../frontend/src/components/SolveView.vue)：左侧历史卡片右上角保留清晰的带边框 `⋮` 三点入口（标签 `white-space: nowrap` 防折行），并支持整张卡片鼠标右键（`@contextmenu.prevent`）就地弹出编辑菜单（防越界、多卡互斥、Esc 关闭）；菜单内点击「删除此轮记录」触发卡片行内二次确认条，接线 `@delete-round`。
7. [`frontend/src/components/QuestionBankPanel.vue`](../../../frontend/src/components/QuestionBankPanel.vue)：分段详情每条提交增加「删除此提交」+ 行内二次确认条。
8. [`frontend/src/components/RoundScreenshots.vue`](../../../frontend/src/components/RoundScreenshots.vue)：
   - 修复网格 `align-items: start` 消除同排未展开卡片留白；
   - 每张截图新增「放大」按钮与展开图下的「点击放大查看清晰原图」条；
   - 新增 `<Teleport to="body">` 全屏截图灯箱预览，支持 50%–300% 按钮与滚轮缩放、同轮多图左右切换（按钮与方向键）、Esc/遮罩关闭，同时 100% 保留原有展开/收起交互与按需加载契约。

### 测试
9. [`pkg/questionbank/manage_and_concurrent_test.go`](../../../pkg/questionbank/manage_and_concurrent_test.go)：新增 `TestDeleteRecordRemovesSingleRoundAndScreenshots`。
10. [`app/questionbank_manage_test.go`](../../../app/questionbank_manage_test.go)：新增 `TestDeleteQuestionBankRecordApp`。
11. [`frontend/history_round_selection_regression_test.mjs`](../../../frontend/history_round_selection_regression_test.mjs)、[`frontend/round_screenshots_regression_test.mjs`](../../../frontend/round_screenshots_regression_test.mjs)、[`frontend/questionbank_history_regression_test.mjs`](../../../frontend/questionbank_history_regression_test.mjs)：补充单轮删除与截图灯箱回归断言。
