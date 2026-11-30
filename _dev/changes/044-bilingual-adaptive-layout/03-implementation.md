# 实现过程记录 03

## 实现日志

| 时间 | 步骤 | 改动内容 | 涉及文件 | 说明 / 决策原因 |
|---|---|---|---|---|
| 2026-11-28 22:32 | 事前归档 | 创建 Change 044 七份模板档案并填写 00/01/02 | `_dev/changes/044-bilingual-adaptive-layout/*` | 遵循动码前先归档规则 |
| 2026-11-28 22:35 | 提示词升级 | 在 `GetSystemBehaviorPrompt()` 增加双语触发总原则与 `<BilingualRules>`；同步 `gen-speed` 简明双语规则；补充 Go 契约测试 | `pkg/domain/prompts.go`, `pkg/domain/prompts_test.go` | 明确英文题与英语解答触发条件、四六级自然难度、`**EN:**`/`**ZH:**` 分段配对与汇总表衔接，且保留既有中文与选择题映射约束 |
| 2026-11-28 22:35 | 桌面端双语与自适应 | 新增 `bilingual-markdown.js` 接入 `markdown-latex.js`；在 `global.css` 与 `SolveView.vue` 加入 `.bilingual-pair`、`.md-table-wrap` 与 `@container answer-pane` / 窄窗断点；新增回归测试 | `frontend/src/utils/bilingual-markdown.js`, `frontend/src/utils/markdown-latex.js`, `frontend/src/styles/global.css`, `frontend/src/components/SolveView.vue`, `frontend/bilingual_layout_regression_test.mjs` | 宽屏左右并排（1.18fr / 1fr）、窄窗上下紧凑对照、英文按词换行、表格横向滚动、代码块豁免 |
| 2026-11-28 22:36 | 同步端双语与自适应 | 升级 `pkg/mobile/web/index.html` 的 `renderMarkdown` 与响应式 CSS；在 `web_dom_test.mjs` 增加双语、流式单边、XSS 转义与表格滚动断言 | `pkg/mobile/web/index.html`, `pkg/mobile/web_dom_test.mjs` | 适配手机竖屏（<600px）、平板与宽屏副屏（≥620px 容器 / ≥960px 视口），保持只读、零存储与原 SSE 协议不变 |
| 2026-11-28 22:37 | 自动验证 | 执行 Go 聚焦与全量测试、`go vet`、`go build`、`go mod verify`、同步端 DOM 回归、20 项前端回归、Vite build 与 `git diff --check` | 见 `04-validation.md` | 全部自动门禁一次性通过 |
| 2026-11-29 11:13 | 同步端卡片 1:1 对齐 | 对齐同步端与本地桌面端双语卡片视觉（左 3.5px 靛紫条、圆角胶囊 `EN`/`中文`、虚线分隔、淡紫中文区底色、浅/深双主题自适应与顶部切换按钮），解析层兼容 CRLF/多空行/列表前缀并合并连续引用块，宽屏左右并排阈值下调至 540px 容器（含 680px `@media` 回退），重打候选 EXE | `pkg/mobile/web/index.html`, `pkg/mobile/web_dom_test.mjs` | 根据用户实机反馈，使同步显示端与本地桌面端保持一致卡片质感 |

## 与计划的偏差

- 无实质偏差。未执行独立 EXE 构建（`wails build`）和根目录稳定版晋升，待用户确认是否需要生成独立候选 EXE 或继续实机测试。

## 关键决策纪要

1. **纯标准 Markdown 双语协议**：采用 `**EN:**` / `**ZH:**` 成对格式，并在桌面/同步端兼容 `English:`、`英文:`、`中文:`、`中文翻译:` 等常见变体及全角/半角冒号。即使在纯文本复制或题库导出 `.md` 中仍保持整洁可读，流式输出仅到达 EN 时以 `.bilingual-single` 占满整宽避免闪烁。
2. **容器查询优先 + 媒体查询协同**：桌面端（`answer-pane`）与同步端（`mobile-answer`）均按实际答案容器宽度 `620px` 自动切换双栏左右对照与单栏上下对照，无论用户拖窄桌面悬浮窗、折叠侧栏还是使用手机竖屏/平板横屏，都能获得最佳阅读节奏。
3. **不破坏答案汇总表**：口语/英文简答题在 `## 最终答案汇总` 表的“可填写答案”列要求单行纯英文（不含换行与 `|`），完全兼容 `pkg/answersummary/parser.go` 与一键复制功能。

## 遗留未完成项

- Windows GUI 实机界面观察、手机真机/副屏浏览及真实视觉模型英语口语题效果验收（`NEEDS_USER`）。
- 独立候选 `wails build`、Commit Boundary Audit 授权双提交与推送均等待用户指令。
