# Change 055 — 实现记录

## 1. 标准双轨 Skill 包（`pkg/questionbank/skills/exam-bank-exporter/`）

- `SKILL.md`：定义防注入/不编造红线、6 类标准题型（`choice`/`visual`/`coding`/`english_speaking`/`fill_blank`/`essay`）、图形题 `needsImage` + `imageIndexes` + `answerDiagram` 绑定规则、简炼 `reviewNote` 约束、本地覆写路径及外部 Agent 离线命令。
- `references/schema.json`：严格 JSON Schema（Draft 2020-12），兼容旧记录并声明新增可选字段。
- `references/question-type-rules.md`：6 类题型的字段提取、视觉题判定与复盘说明细则。
- `templates/standard.md.tmpl`、`templates/compact-review.md.tmpl`、`templates/english-speaking.md.tmpl`：3 套确定性 Go `text/template` 模板（`compact-review` 顶部自动生成「答案速查表」，`english-speaking` 突出中英双语对照）。
- `scripts/validate_export.mjs`：零依赖 Node.js CLI，支持外部 AI Agent 离线校验 JSON 并渲染与客户端一致的 Markdown。

## 2. Go 后端 Skill 引擎与导出改造

- `pkg/questionbank/skill.go`（新增）：
  - `//go:embed all:skills/exam-bank-exporter` 内置默认 Skill，支持 `<UserConfigDir>/Q-Solver/skills/exam-bank-exporter/` 本地安全覆写（路径/软链/体积保护 + 损坏模板自动安全回退内置版）。
  - 实现题型归一与视觉题自动判定（`inferQuestionKind`、`questionNeedsImage`）、配图绑定（`resolveQuestionImages`）、代码/Mermaid 图解安全围栏（中和 HTML 标签与外部 URL）。
- `pkg/questionbank/types.go`：`Question` 新增 `omitempty` 可选字段（`Kind`、`Translation`、`CodeLanguage`、`NeedsImage`、`AnswerDiagram`）；`ExportOptions` 新增 `Template`、`ImagePolicy`。
- `pkg/questionbank/organize.go`：切换至 Skill 整理提示词，对新字段执行长度检查与归一，保持旧 JSON 向后兼容。
- `pkg/questionbank/export.go`：`renderExport` 采集每条提交实际复制到 `assets/` 的截图文件名，依据 `ImagePolicy`（默认 `visual_only`）精准绑定配图并交由 Skill 模板确定性渲染 `<套题名>.md`。
- `app/questionbank.go`：`QuestionBankExportDraft` 与 `QuestionBankExportRequest` 透传 `Template` 与 `ImagePolicy`（默认 `auto` / `visual_only`），不改动既有 Wails 方法签名与 `frontend/wailsjs/**`。

## 3. 前端导出弹窗集成

- `frontend/src/stores/questionbank.js`：草稿新增 `template` / `imagePolicy`，整理完成后刷新草稿保留用户本次选择，并在提交导出时透传后端。
- `frontend/src/components/QuestionBankExportModal.vue`：在「调用模型整理」卡片开启时新增紧凑两列下拉框（整理模板、配图策略），保持单屏布局与既有文案契约。
