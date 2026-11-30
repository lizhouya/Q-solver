# Change 053 — 现状快照

1. `pkg/questionbank/store.go` 仅提供整段清空（`DeleteCurrent`）和已归档整段删除（`DeleteArchivedSession`），缺少单条 `Record` 删除方法。
2. `frontend/src/components/HistoryItem.vue` 菜单只有「导出此会话为图片」与「删除此会话」（仅删整条内存会话，不持久化删除题库单轮）。
3. `frontend/src/components/RoundScreenshots.vue` 使用默认 `stretch` 网格，展开 1 张截图会把同排未展开卡片一起拉高；且图片点击仅触发收起，无放大查看灯箱。
