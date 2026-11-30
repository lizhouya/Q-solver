# Change 053 — 变更请求：历史轮次单条删减编辑与截图放大预览

## 1. 背景与用户反馈（2026-11-30 实机反馈）

1. **单轮记录删减编辑**：一套笔试题库中常混入测试题或误截题目（例如第 1 轮为测试题，第 2/3 轮为正式笔试题）；目前只能清空整段或删除整个 UI 会话，缺少删除单轮记录（同时清理题库记录与截图、同步主界面与模型上下文）的编辑能力。
2. **截图放大查看与预览体验优化**：当前在解题区展开单张截图时，图片在 3 列卡片内过小、同排未展开卡片被拉高留白，且无法点击放大预览细节。

## 2. 变更目标

- **后端单轮删除**：
  - `pkg/questionbank/store.go` 新增 `DeleteRecord(sessionID, recordID string) (SessionInfo, error)`，支持删除当前或历史分段中的单条非运行中记录，同步剔除 `Conversation` 快照引用，在 `session.json` 原子保存成功后再物理清理无引用截图文件。
  - `app/questionbank_manage.go` 新增 `DeleteQuestionBankRecord(sessionID, recordID string, confirmed bool)`，要求显式确认、无在途解题/整理任务，并在删除当前活动段记录后重建模型上下文。
- **前端轮次删减入口**：
  - 左侧历史记录卡片 `HistoryItem.vue` 菜单新增「删除此轮记录」与卡片内联二次确认条（不误删整套会话，不使用 `window.confirm`）。
  - `QuestionBankPanel.vue` 分段详情每条提交新增「删除此提交」与内联二次确认条。
  - `solution.js` 新增 `removeRound` / `removeRoundById`，删除单轮后平滑选中同会话相邻轮次，实时刷新题库状态。
- **前端截图放大灯箱**：
  - `RoundScreenshots.vue` 修复多图网格 `align-items: start` 消除空卡片留白，每张截图提供一键「放大预览」入口，打开全屏灯箱支持 50%–300% 缩放（按钮/滚轮）、同轮多图左右切换（按钮/方向键）、Esc/遮罩关闭，同时 100% 兼容原有展开/收起及图片按需加载契约。
