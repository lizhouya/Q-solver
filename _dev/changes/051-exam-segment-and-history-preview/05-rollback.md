# Change 051 — 回滚预案与执行记录

## 回滚预案

1. 本变更不修改本地题库 JSON 结构、配置加密格式或依赖清单，回滚无数据迁移风险。
2. 如需单独回滚，还原 `pkg/questionbank/export.go`、`frontend/src/stores/solution.js`、`frontend/src/components/HistoryItem.vue`、`frontend/src/components/SolveView.vue`、`frontend/src/stores/questionbank.js`、`frontend/src/components/QuestionBankPanel.vue`、`frontend/src/components/NextExamConfirm.vue`、`frontend/src/components/QuestionBankExportModal.vue` 及对应测试文件即可。
3. 根目录稳定版 `build/bin/Q-Solver.exe` 在用户实机验收并明确授权晋升前保持不变，随时可直接启动回退。
