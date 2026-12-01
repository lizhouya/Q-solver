# Change 055 — 实施方案

## 1. 架构设计（双轨固定化 Skill 引擎）

1. **标准 Skill 目录**：`pkg/questionbank/skills/exam-bank-exporter/`
   - `SKILL.md`：完整 Agent Skill 规范（YAML frontmatter、防注入与防编造红线、6 类题型判定、`needsImage` 与配图绑定规则、字段清洗规范、模板说明与外部复用命令）。
   - `references/schema.json`：严格 JSON Schema（对应 `Question` 既有与新增可选字段）。
   - `references/question-type-rules.md`：6 类题型（`choice`、`visual`、`coding`、`english_speaking`、`fill_blank`、`essay`）提取与排版细则。
   - `templates/standard.md.tmpl`：标准逐题解析模板（100% 兼容 Change 031 逐题解析结构）。
   - `templates/compact-review.md.tmpl`：考前速查模板（顶部新增「答案速查表」+ 逐题卡片）。
   - `templates/english-speaking.md.tmpl`：英语口语双语模板（突出 EN 题干/回答与中文对照）。
   - `scripts/validate_export.mjs`：零依赖 Node.js 校验与确定性渲染脚本，供外部 Agent 离线复用。

2. **后端加载与渲染引擎**：
   - 新增 `pkg/questionbank/skill.go`：
     - `//go:embed all:skills/exam-bank-exporter` 内置默认 Skill；
     - 可选读取 `<UserConfigDir>/Q-Solver/skills/exam-bank-exporter/` 本地用户覆写文件（路径安全校验、大小上限保护、失败安全回退内置版）；
     - 提供 `BuildOrganizePrompt()`、题型/配图策略规范化函数与确定性 `text/template` 渲染器（保留全部 `modelMarkdown` / `heading` 防 XSS 与防外链清洗）。
   - 修改 `pkg/questionbank/types.go`：为 `Question` 新增可选 `omitempty` 字段（`Kind`、`Translation`、`CodeLanguage`、`NeedsImage`、`AnswerDiagram`），为 `ExportOptions` 新增 `Template`、`ImagePolicy`。
   - 修改 `pkg/questionbank/organize.go`：切换至 Skill 提示词，增加新字段安全长度检查、题型归一与视觉题自动 `NeedsImage` 推断；保持旧 JSON 100% 兼容。
   - 修改 `pkg/questionbank/export.go`：`renderExport` 记录每条提交复制到 `assets/` 的真实文件名，依据 `ImagePolicy`（默认 `visual_only`）和 `question.ImageIndexes` 精准绑定配图，再交由 Skill 模板渲染 `<套题名>.md`。
   - 修改 `app/questionbank.go`：在 `QuestionBankExportDraft` 与 `QuestionBankExportRequest` 中透传 `Template` 与 `ImagePolicy`（不改动 Wails 绑定方法签名与 `frontend/wailsjs/**`）。

3. **前端导出弹窗集成**：
   - 修改 `frontend/src/stores/questionbank.js`：`emptyExportDraft` 增加 `template: 'auto'`、`imagePolicy: 'visual_only'`，草稿刷新保留用户本次选择，导出提交透传至后端。
   - 修改 `frontend/src/components/QuestionBankExportModal.vue`：在「调用模型整理」卡片开启时展示紧凑两列下拉框（整理模板、配图策略），保持单屏布局及所有既有回归文案契约。

## 2. 涉及文件清单

- 新增：`pkg/questionbank/skills/exam-bank-exporter/**`、`pkg/questionbank/skill.go`、`pkg/questionbank/skill_export_test.go`
- 修改：`pkg/questionbank/types.go`、`pkg/questionbank/organize.go`、`pkg/questionbank/export.go`、`app/questionbank.go`、`frontend/src/stores/questionbank.js`、`frontend/src/components/QuestionBankExportModal.vue`、`frontend/questionbank_history_regression_test.mjs`
- 治理：`_dev/changes/055-questionbank-export-skill/*`、`_dev/changes/INDEX.md`

## 3. 风险与回滚预案

- **风险 1**：模板输出改变导致既有 Change 031 测试（如“纯文字整理稿不应包含图片”“每道题恰好一个 `###### 参考答案与解析`”）失败。
  - 缓解：默认 `ImagePolicy` 为 `visual_only`，纯文字题不嵌图；`standard.md.tmpl` 严格保留所有既有标题层级、空字段回退和清洗函数。
- **风险 2**：模型未返回新字段或返回未知题型值。
  - 缓解：所有新字段均可选，服务端做规范化与启发式视觉题识别，不因新字段缺失报错。
- **回滚**：见 `05-rollback.md`，可整包回退且不破坏既有 `session.json` 数据格式。
