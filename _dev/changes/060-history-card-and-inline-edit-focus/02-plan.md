# 实施方案 — 02

## 1. 修改清单
1. `frontend/src/components/HistoryItem.vue`：为 `.history-item` 添加 `flex-shrink: 0;`。
2. `frontend/src/components/SolveView.vue`：引入 `api` 与 `onBeforeUnmount`，进入 `editingSessionMeta` 时调用 `api.restoreFocus().catch(() => {})`，退出编辑（含取消、保存成功、切换分段、组件卸载）且无设置/题库弹窗打开时调用 `api.removeFocus().catch(() => {})`。
3. 回归验证：在 `frontend/questionbank_history_regression_test.mjs` 或新增断言覆盖以上两点，并重编候选 EXE 供实机验收。
