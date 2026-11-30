# Change 051 — 总结与注意事项

状态：候选版待实机验收（未提交、未推送、未晋升稳定版、未 Close）

## 根因总结

- 左侧历史记录卡片预览字号忽大忽小的根本原因不是截图识别本身，而是 `HistoryItem.vue` 用 `v-html` 直接渲染了截断后的 Markdown 片段（`#` 变超大 `<h1>`、`###` 变 `<h3>`、半截 `**` 与 `>` 符号外露），叠加 `.history-item` 的 `overflow: visible` 造成压盖时间戳。
- 改为前端统一纯文本结构化摘要清洗 + 纯文本渲染 + 弹性 2 行截断后，无论模型回复何种 Markdown 结构，卡片预览视觉表现都完全统一。

## 工作区与授权状态

- 分支：`dev/qsolver-custom`（`main` 与 `upstream` 未触碰）。
- 工作区：**仅有 Change 050 + Change 051 预期未提交修改**；未执行 `git add` / `commit` / `push`，未晋升 `build/bin/Q-Solver.exe`。
- 待用户实机测试 `build/bin/testing/current/Q-Solver-candidate-change051.exe` 确认满意并明确授权后，再执行稳定版晋升、提交与推送。
