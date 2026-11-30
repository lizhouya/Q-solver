# Change 053 — 实施方案

## 涉及文件范围

- 后端：
  - `pkg/questionbank/store.go`（新增 `DeleteRecord(sessionID, recordID string) (SessionInfo, error)`）
  - `app/questionbank_manage.go`（新增 `DeleteQuestionBankRecord(sessionID, recordID string, confirmed bool)`）
  - `pkg/questionbank/manage_and_concurrent_test.go` & `app/questionbank_manage_test.go`（新增单轮删除、上下文引用裁剪、截图文件清理与边界保护单测）
- 前端：
  - `frontend/src/services/api.js`（新增 `deleteQuestionBankRecord`）
  - `frontend/src/stores/solution.js`（新增 `removeRound`、`removeRoundById`）
  - `frontend/src/stores/questionbank.js`（新增 `deleteRecord(sessionId, recordId, confirmed)`，联动刷新状态、详情与实时历史）
  - `frontend/src/components/HistoryItem.vue`（菜单新增「删除此轮记录」与卡片行内二次确认条）
  - `frontend/src/components/SolveView.vue`（接线 `@delete-round`）
  - `frontend/src/components/QuestionBankPanel.vue`（分段详情每条提交增加「删除此提交」行内二次确认）
  - `frontend/src/components/RoundScreenshots.vue`（修复网格对齐，新增放大查看按钮与全屏可缩放/可切图灯箱预览）
  - `frontend/history_round_selection_regression_test.mjs`、`frontend/round_screenshots_regression_test.mjs`、`frontend/questionbank_history_regression_test.mjs`（补充完整回归断言）
