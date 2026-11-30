# 变更请求 — 00

| 字段 | 值 |
|---|---|
| 变更编号 | `044-bilingual-adaptive-layout` |
| 提出人 | 用户 |
| 提出日期 | 2026-11-28 |
| 关联 Change | 复用并兼容 Change 022 答案汇总表、Change 033 同步端答案空间优化、Change 041 选择题映射一致性 |
| 状态 | `进行中 / 自动验证通过 / GUI 与真实模型 NEEDS_USER / 待提交` |

## 1. 背景与问题

当前 Q-Solver 的系统提示词（`pkg/domain/prompts.go`）只规定“默认使用简体中文回答”，没有针对英文题目或明确要求用英语作答的题目（如求职英语口语题、英文开放问答题、英文客观题）制定双语回答规范：

1. 遇到英文题或“请用英语回答”类题目时，模型可能只给中文分析，或英文与中文混杂无序，缺少便于直接作答/口头复述的中英对照结构。
2. 针对英语口语题（如 `When you study, do you prefer listening to music or focusing without it?`），模型容易输出过于书面化或偏高难的词汇句式，不符合日常求职/大学英语四六级（CET-4/CET-6）左右的实用口语水平。
3. 在不同显示端设备上（桌面宽窗、桌面窄悬浮窗、手机竖屏、平板/副屏宽屏），双语内容缺少结构化对照排版与窄屏防溢出适配（包括表格横向滚动与英文按词换行）。

## 2. 目标

1. **双语触发规范**：截图题目为英文，或题干明确要求用英语解答时，自动以中英双语给出回答；纯中文且未要求英语作答的题目继续保持默认简体中文。
2. **四六级口语与双语结构**：英语口语/开放问答类题目默认按一般大学英语四六级（CET-4/CET-6）左右的自然难度生成内容，按意群拆成 2～4 个简短段落，使用 `**EN:**` 与 `**ZH:**` 成对输出；英文客观题保留选项映射优先与一致性约束并给出简明双语说明；快速解题（`gen-speed`）同步保持简洁双语。
3. **兼容答案汇总与复制**：保留 `## 最终答案汇总` 固定三列表格契约；客观题保持纯选项/纯值，英语口语与英文简答题在“可填写答案”列提供单行纯英文回答以便直接复制。
4. **双端设备自适应排版**：桌面端与手机同步端均识别双语成对段落并渲染为语义双语卡片——宽显示区自动左右并排对照（左英右中），窄显示区/手机竖屏自动上下紧凑对照（英上中下、主次清晰），并增强表格横向滚动与英文词级换行。

## 3. 验收标准

- [x] `pkg/domain/prompts.go` 全局系统规则明确英文题或要求英语解答时触发中英双语回答，普通中文题维持简体中文，且不破坏纯 OCR/纯翻译等场景边界。
- [x] 全局系统规则明确英语口语/开放题默认使用大学英语四六级（CET-4/CET-6）左右自然表达、分段简短、使用 `**EN:**` / `**ZH:**` 成对格式，并与 `## 最终答案汇总` 表格兼容。
- [x] `gen-speed` 场景提示同步支持英文题/要求英语解答的简洁双语输出，同时保留选择题映射核对要求。
- [x] 桌面端（`frontend/src/utils/bilingual-markdown.js`、`markdown-latex.js`、`global.css`、`SolveView.vue`）正确将紧凑换行和空行分隔的 EN/ZH 对渲染为 `.bilingual-pair`，流式单边 EN 不错乱，代码块内文本不被误替换，并基于容器宽度与窗口宽度自适应切换左右/上下排版及表格横向滚动。
- [x] 同步端（`pkg/mobile/web/index.html`）同步支持 `.bilingual-pair` 渲染与多设备自适应排版（手机竖屏紧凑上下对照、平板/副屏宽区左右并排、表格防撑破），且保持零存储、零 `console`、安全转义与既有 SSE/历史/复制行为不变。
- [x] 新增并通过 Go 契约测试、桌面双语 Markdown 渲染回归测试、同步端 DOM 回归测试，且全量 `go test ./...`、`go vet ./...`、`go build ./...`、全部 `frontend/*_test.mjs` 与 `npm --prefix frontend run build` 通过。
- [ ] Windows GUI 与真实视觉模型针对英文口语题（如 `When you study, do you prefer listening to music or focusing without it?`）的效果验收（`NEEDS_USER`）。

## 4. 非目标 / 明确不做

- 不新增第二次模型调用，不新增第三方依赖，不修改 `go.mod` / `go.sum` / `frontend/package.json`。
- 不修改 `pkg/answersummary` 解析 schema、题库存储格式、Wails API bindings 或 Mobile SSE 协议字段。
- 不修改用户个人配置或密钥，不调用真实在线 LLM API。
- 不自动执行 `git commit` / `git push` / Tag / Release，不覆盖根目录稳定版 `build/bin/Q-Solver.exe`。

## 5. 影响面预估

- 业务源码：
  - `pkg/domain/prompts.go`
  - `frontend/src/utils/bilingual-markdown.js`（新增纯工具模块）
  - `frontend/src/utils/markdown-latex.js`
  - `frontend/src/styles/global.css`
  - `frontend/src/components/SolveView.vue`
  - `pkg/mobile/web/index.html`
- 测试文件：
  - `pkg/domain/prompts_test.go`
  - `frontend/bilingual_layout_regression_test.mjs`（新增）
  - `pkg/mobile/web_dom_test.mjs`
- 构建派生：
  - `frontend/dist/**`（通过 `npm --prefix frontend run build` 同步校验，注意观察 git 状态）
- 治理文档：
  - `_dev/changes/044-bilingual-adaptive-layout/00~06` 与 `_dev/changes/INDEX.md`

## 6. 附带约束

- 遵循 `AGENTS.md > CLAUDE.md > Change 044`。
- 工作分支保持 `dev/qsolver-custom`，不触碰 `main` 或 `upstream`。
- 不输出任何密钥或个人配置实值；测试均离线运行。
