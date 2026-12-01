# Change 055 — 总结与注意事项

状态：自动验证与候选构建通过 / race BLOCKED / GUI 实测 NEEDS_USER / 待提交、未推送、未晋升稳定版、未 Close

- 本次将题库导出整理规范沉淀为标准双轨 Skill（`pkg/questionbank/skills/exam-bank-exporter/`），同时内置到 Q-Solver（支持 `%APPDATA%\Q-Solver\skills\exam-bank-exporter\` 本地覆写自定义模板或提示词）并可供外部 AI Agent 直接复用。
- 支持 6 类题型区分与 3 种固定导出模板（`auto` 自动适配 / `standard` 标准逐题 / `compact-review` 考前速查含答案表 / `english-speaking` 英语口语双语），并支持图形题按需自动嵌入原图（`visual_only` 默认推荐 / `all` / `none`）及可选 `answerDiagram` 图解围栏。
- 工作区当前**仅有 Change 055 预期未提交修改**；未执行 `git add` / `commit` / `push`，未覆盖 `build/bin/Q-Solver.exe`。待用户实机确认 `Q-Solver-candidate-change055.exe` 并明确授权后再执行晋升与双提交。
