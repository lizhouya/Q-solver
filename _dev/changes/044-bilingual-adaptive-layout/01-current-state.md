# 现状快照 — 01

## 1. 涉及文件清单

| 文件 | 当前职责摘要 | 关键行 / 符号 | 备注 |
|---|---|---|---|
| `pkg/domain/prompts.go` | 全局系统行为规范与全部场景提示词 | `GetSystemBehaviorPrompt()` (L145-196), `promptMap["gen-speed"]` (L235-251) | 当前仅规定“默认使用简体中文回答”，无英文题/口语题双语规范及四六级难度约定 |
| `pkg/domain/prompts_test.go` | 系统提示与 `gen-speed` 契约测试 | `TestSystemBehaviorPromptAnswerSummaryContract`, `TestSystemBehaviorPromptChoiceConsistencyContract`, `TestSpeedPromptPreservesChoiceMappingCheck` | 离线纯字符串契约校验 |
| `pkg/answersummary/parser.go` | 解析末尾 `## 最终答案汇总` 三列表格 | `Parse()`, `validateDirectValue()`, `maxValueRunes = 2000` | 已原生支持“简答”题型的单行英文答案，本次无需修改 |
| `frontend/src/utils/markdown-latex.js` | 桌面端 Markdown + LaTeX + 代码块渲染 | `renderMarkdownWithLatex()` (L154-171) | 经 `marked.parse` 渲染后直接返回 HTML，无双语块结构化处理与表格滚动包裹 |
| `frontend/src/styles/global.css` | 桌面端全局样式及 `.md-body` 排版 | `.md-body` (L136-378) | 有基础暗/亮双主题排版，缺少 `.bilingual-pair` 容器查询响应式样式与 `.md-table-wrap` |
| `frontend/src/components/SolveView.vue` | 桌面端解题主视图布局 | `.left-panel` (L222-241), `.content-area` (L316-320), `.ai-response` (L337-341) | `.left-panel` 固定 200px，`.content-area` 固定 `padding: var(--sp-5)`，无容器查询与窄窗自适应 |
| `pkg/mobile/web/index.html` | 局域网同步端单页应用（内联 CSS/JS） | `.md` 样式 (L139-169), 响应式断点 (L250-258), `renderMarkdown()` (L498-580) | 仅在 `<900px` 切换历史栏为顶部 strip，答案区无手机窄屏/平板宽屏排版优化与双语对照卡片 |
| `pkg/mobile/web_dom_test.mjs` | 同步端 DOM / SSE / 复制 / 快捷键回归测试 | 全文 (L1-529) | 使用 Node `vm` 校验内联脚本行为与静态约束 |

## 2. 关键代码现状

### 2.1 `pkg/domain/prompts.go`
- `<BehaviorRules>` 首条为 `<Rule>默认使用简体中文回答。</Rule>`，无针对英文题目或要求英文作答的分支策略。
- `<QuestionAnsweringRules>` 已含多图合并、题号优先级、选择题先映射后回填字母、以及末尾唯一 `## 最终答案汇总` 三列表格规范。
- `gen-speed` 强调简短直接，并包含选择题映射与一致性核对，但未说明英文题/口语题如何简洁双语输出。

### 2.2 桌面端渲染与布局
- `frontend/src/stores/solution.js` 的普通渲染与流式渲染均直接调用 `renderMarkdownWithLatex(md)`。
- `SolveView.vue` 的 `#content` 元素具有类 `content-area md-body`，内部 `.ai-response` 通过 `v-html` 展示渲染结果。
- `global.css` 中 `.md-body` 设置 `word-break: break-word;`，表格 `width: 100%` 直接排布，窄窗下宽表格易挤压变形。

### 2.3 同步端渲染与布局
- `pkg/mobile/web/index.html` 中 `renderMarkdown(md)` 逐行解析标题、代码块、表格、引用、列表和普通段落；`paragraphWithLabel` 仅高亮 `答案：` / `正确答案：` / `解析：` 前缀。
- CSS 断点当前仅覆盖 `@media (max-width: 899px)`（历史栏转顶部 strip）和 `@media (max-width: 560px)`（底部截图 Dock 纵向排列）。

## 3. 相关配置

- 当前分支：`dev/qsolver-custom`，远程：`origin` (`lizhouya/Q-solver`) 与 `upstream` (`jym66/Q-solver`)。
- 改动前工作区状态：`git status --short` 为空。
- 未读取或修改任何用户个人配置、API Key 或 Mobile Token。

## 4. 依赖与构建现状

- `go.mod`：Go 1.24.1，Wails v2.11.0（保持不变）。
- `frontend/package.json`：Vue 3 + Pinia + Vite + marked + katex + highlight.js（保持不变）。

## 5. 运行行为现状

- 截图解题统一经 `app/solve.go` → `pkg/solution/solution.go`（`buildSystemPrompt` 拼接 `GetSystemBehaviorPrompt()` + `GetPrompt(DomainId)` + 可选简历）→ LLM 流式返回 → 桌面端 `SolveView.vue` 与同步端 `pkg/mobile/web/index.html` 同步渲染。

## 6. 已知现状问题

- 本机历史记录显示 `go test -race` 存在环境阻塞（启动阶段 `0xc0000139`），本次非处理目标；如遇阻塞如实记录。
- 本次不包含对 `build/bin/Q-Solver.exe` 的自动晋升或 GitHub Release。
