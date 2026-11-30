# 实施方案 — 02

## 1. 方案概述

从“模型输出规范”与“双端自适应排版”两层协同优化英文题/英语口语题体验：

1. **提示词层**：在 `pkg/domain/prompts.go` 的 `GetSystemBehaviorPrompt()` 新增 `<BilingualRules>`（并同步更新 `<BehaviorRules>` 与 `gen-speed`），约定当截图题目为英文或题目要求用英语作答时输出中英双语；英语口语/开放题默认采用大学英语四六级（CET-4/CET-6）左右的自然表达，拆分为 2～4 个简短段落并以 `**EN:**` / `**ZH:**` 成对输出；末尾继续输出兼容 `pkg/answersummary` 的 `## 最终答案汇总` 表格（口语/英文简答在“可填写答案”列提供单行纯英文内容）。
2. **桌面端展示层**：新增纯工具 `frontend/src/utils/bilingual-markdown.js`，在 `markdown-latex.js` 渲染后识别相邻的 EN/ZH 段落（兼容单 `<p>` 内紧邻换行、空行分隔相邻 `<p>`、流式单边 EN 与常见中英文标签变体，跳过 `<pre>`/`<code>`）并结构化为 `.bilingual-pair` 语义块，同时为 Markdown 表格增加 `.md-table-wrap` 横向滚动容器；在 `global.css` 与 `SolveView.vue` 中结合 CSS Container Queries（`@container answer-pane`）和窗口断点实现宽区左右并排对照、窄窗上下紧凑对照及英文按词换行。
3. **同步端展示层**：在 `pkg/mobile/web/index.html` 的原生 `renderMarkdown` 中实现同样的安全双语块组合与表格滚动包裹，并通过 `@container mobile-answer` 与 `@media` 响应式规则适配手机竖屏（紧凑上下对照）、手机横屏/平板与宽屏副屏（左右并排对照），保持零浏览器存储与原有 SSE/历史/复制契约不变。

## 2. 分步实施计划

| 步骤 | 操作 | 涉及文件 | 预期产出 | 完成标志 |
|---|---|---|---|---|
| 1 | 完善 `pkg/domain/prompts.go` 双语与口语四六级规则，新增契约测试 | `pkg/domain/prompts.go`, `pkg/domain/prompts_test.go` | 全局与快速模式具备清晰双语/四六级/汇总衔接契约 | `go test ./pkg/domain -count=1` 全通过 |
| 2 | 新增桌面双语 Markdown 后处理模块并接入 `markdown-latex.js` | `frontend/src/utils/bilingual-markdown.js`, `frontend/src/utils/markdown-latex.js` | 稳定渲染 `.bilingual-pair` 与 `.md-table-wrap`，保护代码块 | 新增回归测试通过 |
| 3 | 优化桌面端双语与窄窗自适应排版样式 | `frontend/src/styles/global.css`, `frontend/src/components/SolveView.vue` | 暗/亮双主题下宽区左右对照、窄窗上下对照、表格可滚 | Vite build 与前端回归测试通过 |
| 4 | 升级同步端双语渲染与多设备自适应排版，补充 DOM 回归测试 | `pkg/mobile/web/index.html`, `pkg/mobile/web_dom_test.mjs` | 手机/平板/副屏自适应双语卡片与表格防溢出 | `node pkg/mobile/web_dom_test.mjs` 与 `go test ./pkg/mobile` 通过 |
| 5 | 执行全量自动验证并检查 diff 与边界 | 测试/构建命令 | Go 全量测试/vet/build、前端全量回归与 build、`git diff --check` | 全部记录在 `04-validation.md` |
| 6 | 补齐 `03`~`06` 与 `INDEX.md`，整理待提交边界说明 | `_dev/changes/044-bilingual-adaptive-layout/*`, `_dev/changes/INDEX.md` | 完整可追溯治理档案，保持未提交待授权状态 | 无越界修改、无 secret 泄漏 |

## 3. 涉及业务源码的改动清单

允许修改 / 新增：

- `pkg/domain/prompts.go`：增加双语触发规则、四六级口语自然度与 `**EN:**` / `**ZH:**` 成对格式规范、汇总表衔接规则，以及 `gen-speed` 双语精简约定。
- `pkg/domain/prompts_test.go`：新增双语与口语规则契约测试。
- `frontend/src/utils/bilingual-markdown.js`（新增）：纯 HTML/Markdown 后处理函数，用于转换双语对照块与包裹表格滚动容器。
- `frontend/src/utils/markdown-latex.js`：接入 `enhanceBilingualLayout` 后处理。
- `frontend/src/styles/global.css`：新增 `.bilingual-pair`、`.bilingual-col`、`.bilingual-en`、`.bilingual-zh`、`.bilingual-badge`、`.md-table-wrap` 与容器查询自适应规则。
- `frontend/src/components/SolveView.vue`：为 `.content-area` 启用容器查询，增加窄桌面窗自适应间距与侧栏宽度优化。
- `frontend/bilingual_layout_regression_test.mjs`（新增）：验证桌面双语识别、流式单边、代码块豁免、表格包裹及响应式 CSS 规则。
- `pkg/mobile/web/index.html`：升级 `renderMarkdown` 支持安全双语块与表格包裹，完善手机竖屏/横屏/平板/副屏自适应排版 CSS。
- `pkg/mobile/web_dom_test.mjs`：新增同步端双语渲染、流式单边、XSS 转义、表格包裹与响应式样式断言。

禁止越界修改：

- `pkg/answersummary/**`、`pkg/solution/**`、`app/**`、`go.mod`、`go.sum`、`frontend/package.json`、`frontend/package-lock.json`、`frontend/wailsjs/**`、`wails.json`。
- `build/bin/Q-Solver.exe` 及 `build/bin/releases/**`。
- 用户个人配置文件与历史 Change 档案。

## 4. 测试与验证计划

1. `go test ./pkg/domain -count=1 -v`
2. `go test ./pkg/answersummary ./pkg/solution ./pkg/mobile -count=1`（验证对答案汇总解析、解题链路和 Mobile 内嵌页零破坏）
3. `node frontend/bilingual_layout_regression_test.mjs`
4. `node pkg/mobile/web_dom_test.mjs`
5. 全部 `frontend/*_test.mjs` 回归脚本
6. `npm --prefix frontend run build`
7. `go test ./... -count=1`
8. `go vet ./...`
9. `go build ./...`
10. `git diff --check` 与变更范围边界检查

## 5. 回滚预案

采用定向还原（恢复上述白名单业务源码文件并删除新增的 `frontend/src/utils/bilingual-markdown.js` 与 `frontend/bilingual_layout_regression_test.mjs`），无配置迁移或数据格式变更，零数据影响。若后续已提交，经用户授权后使用 `git revert`。

## 6. 风险与对策

| 风险 | 影响 | 对策 |
|---|---|---|
| 模型未严格按 `**EN:**` / `**ZH:**` 输出而使用变体（如 `**English:**` / `**中文：**`） | 双语卡片不生效 | 在桌面和同步端解析器同时兼容常见中英文标签与全角/半角冒号，且未命中时天然回退为工整 Markdown |
| 英文口语题 `## 最终答案汇总` 单元格换行或超长导致解析失败 | 复制答案按钮不可用 | 提示词明确要求英文口语/简答题在汇总表“可填写答案”列填单行纯英文、不含换行与 `|`；补充 `answersummary.Parse` 兼容性验证 |
| 流式输出时 EN 已到但 ZH 尚未到达 | 宽屏双列出现空右栏或闪烁 | 未配对单边标记 `.bilingual-single` 占满整宽，ZH 到达后平滑过渡为双列 |
| 普通中文题目误触发双语或影响 `gen-ocr` / `gen-trans` | 干扰非英语场景 | 明确触发边界：仅在题目为英文或明确要求英语解答的解题场景生效 |
| 手机竖屏或桌面窄窗下长英文词或宽表格撑破横向滚动 | 页面出现横向抖动 | `.md-table-wrap` 局部横向滚动；英文正文启用 `overflow-wrap: break-word; word-break: normal;` |
