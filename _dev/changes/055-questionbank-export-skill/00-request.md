# Change 055 — 需求请求（questionbank-export-skill）

## 1. 背景与痛点

当前题库导出（`pkg/questionbank/organize.go`、`pkg/questionbank/export.go`）存在以下问题：
1. 整理提示词与 Markdown 渲染格式全部硬编码在 Go 源码中，难以沉淀为可复用、可维护、可被外部 AI Agent（如 Claude Code / Antigravity / Codex）直接复用的标准 Skill。
2. 不同题型（选择题、图形推理/图表题、编程算法题、英语口语/翻译题、填空题、简答论述题）混用同一套平铺排版，缺乏题型区分与针对性结构（如答案速查表、代码围栏、英文口语中英对照）。
3. 整理稿 `<套题名>.md` 当前完全不附带截图：遇到行测图形推理、图表数据、电路/几何/UI 题等强视觉依赖题目时，单看整理稿无法直接复盘题干与图形选项，必须反复跳转 `原始记录.md`。

## 2. 用户目标

1. 将题库整理与导出规范抽离为标准 **双轨 Skill**（`exam-bank-exporter`）：
   - Q-Solver 内部通过 `//go:embed` 内置加载，并支持 `%APPDATA%\Q-Solver\skills\exam-bank-exporter\` 本地目录覆写，实现确定性、固定化的 Markdown 输出；
   - 同时满足标准 Agent Skill 目录结构（`SKILL.md` + `references/` + `templates/` + `scripts/`），可供外部 AI Agent 直接复用。
2. 明确区分 **6 类题型**（`choice` / `visual` / `coding` / `english_speaking` / `fill_blank` / `essay`），并向后兼容旧 `session.json` 记录。
3. 针对带图形的题目，支持**按需保存与嵌入题目原图**及可选图解（`answerDiagram`）：
   - 默认策略为「仅图形题自动附原图（推荐）」，纯文字题保持整洁无图，图形题直接在整理稿中嵌入对应 `assets/<截图>`；
   - 同时支持用户按需切换「全部题目附原图」或「整理稿不附图片」，并支持切换输出模板（`自动适配` / `标准逐题解析` / `考前速查（含答案表）` / `英语口语双语`）。

## 3. 验收标准

- [ ] 新增标准 Skill 包 `pkg/questionbank/skills/exam-bank-exporter/`，包含 `SKILL.md`、`references/schema.json`、`references/question-type-rules.md`、`templates/*.md.tmpl` 与 `scripts/validate_export.mjs`。
- [ ] `pkg/questionbank/types.go` / `organize.go` / `export.go` / `skill.go` 支持 6 类题型可选字段、Skill 驱动整理提示词、用户本地覆写安全回退、固定模板渲染及 `visual_only` / `all` / `none` 三种配图策略。
- [ ] 所有既有 Go 单测、前端回归测试及 Change 031 逐题解析契约全部保持通过，旧 `session.json` 零破坏兼容。
- [ ] 前端导出弹窗新增紧凑的「整理模板」与「配图策略」选择项，不破坏单屏简洁布局。
- [ ] 构建独立候选版 `build/bin/testing/current/Q-Solver-candidate-change055.exe`，不覆盖已晋升的 Change 054 稳定版 `build/bin/Q-Solver.exe`，不提交、不推送。
