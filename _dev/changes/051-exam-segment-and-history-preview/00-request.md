# Change 051 — 变更请求：套题分段管理闭环、切换下一分段与历史预览字号统一

## 1. 背景与用户反馈（2026-11-30 实机测试反馈）

用户在实机测试 Change 050 候选版后提出 3 点核心优化诉求并附 3 张实机截图：

1. **每套笔试题库分段管理闭环**：面向“参加某单位笔试的一整套题库”，需要清晰完成当前套题命名/识别、清空、结束、切换下一套、导出（整理提取题目和答案生成完整 Markdown 题库文件）等全流程管理。
2. **分段管理面板增加切换下一分段操控**：主界面底部操作栏已有「开始下一套」，希望在「笔试题库」分段管理面板中也提供「开始下一套」操控入口，无需退回主界面即可封存当前套题并进入下一分段。
3. **左侧「历史记录」轮次卡片预览文字大小统一**：实机截图中第 1 轮卡片文字巨大并压住底部时间戳、第 2 轮中等粗体、第 3 轮较小且露出 `> **作答要求...` 原始符号，需要统一字号、字重与结构化纯文本摘要格式。

## 2. 变更目标

- **历史卡片预览彻底统一**：废弃卡片预览的 Markdown HTML 渲染（`v-html`），在前端 store 中对模型回答做确定性纯文本结构化摘要清洗（剔除 `#`/`>`/`**`/代码块/表格符号与重复题型提示头），并在 `HistoryItem.vue` 以纯文本 + 统一字号/行高/2 行截断 + 防溢出布局呈现。
- **分段管理闭环完善**：
  - `QuestionBankPanel.vue` 顶部当前分段显示真实套题名称（`sessionTitle`），支持行内快捷重命名，并新增「开始下一套」按钮直连 `NextExamConfirm`。
  - 在分段管理面板内确认「开始下一套」后自动刷新最近分段列表；重命名分段后同步更新主解题区标题；已导出历史分段支持直达导出文件夹。
  - `NextExamConfirm.vue` 采用实心弹窗背景 `var(--surface-popover)`；`QuestionBankExportModal.vue` 增加整理进度条与取消整理入口，明确呈现整套 Markdown 题库导出流程。
  - 后端 `pkg/questionbank/export.go` 的 `normalizedExportName` 优先回退 `session.Name`，保证重命名后的套题在所有导出路径下产出一致的 `<套题名>.md`。

## 3. 非目标与安全红线

- 不破坏既有 `history_round_selection_regression_test.mjs`、`questionbank_history_regression_test.mjs`、`questionbank_continuation_regression_test.mjs` 等所有回归契约。
- 不改动 `main` 分支、不自动 commit/push/promote/release、不修改受保护依赖与 Wails 绑定文件。
