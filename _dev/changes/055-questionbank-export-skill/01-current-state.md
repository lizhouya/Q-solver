# Change 055 — 现状快照

- 分支：`dev/qsolver-custom`，当前基线提交 `5b98fa1`（Changes 050–054 已完成双提交并推送至 `origin/dev/qsolver-custom`，工作区干净）。
- 当前稳定版：`build/bin/Q-Solver.exe`（Change 054 晋升版，SHA-256 `A03D07F2AEDF1C473EB5DFEC591CA84DF4F8B024DA2E32D15243255ABB79E5E2`）。
- 现状代码：
  - `pkg/questionbank/types.go`：`Question` 含 `Title`、`Stem`、`Category`、`Type`、`Options`、`KnowledgePoints`、`KeyPoints`、`ReferenceAnswer`、`ImageIndexes`、`ReviewNote`；`ExportOptions` 含 `GroupBy`、`Name`、`Company`、`Issuer`、`Type`、`Directory`、`RawOnly`。
  - `pkg/questionbank/organize.go`：`organizePrompt` 为单段硬编码字符串，未区分 6 类题型，也未输出 `needsImage` / `translation` / `codeLanguage` / `answerDiagram`。
  - `pkg/questionbank/export.go`：`renderExport` 已将全部截图复制到 `<exportDir>/assets/` 并在 `原始记录.md` 中引用，但 `<套题名>.md` 由硬编码 `strings.Builder` 拼接，无模板切换能力，也未在图形题中按需嵌入 `assets/` 原图。
  - `app/questionbank.go`：`QuestionBankExportDraft` 与 `QuestionBankExportRequest` 尚未透传 `Template` 与 `ImagePolicy`。
  - `frontend/src/components/QuestionBankExportModal.vue` 与 `frontend/src/stores/questionbank.js`：采用单卡片模式切换，尚未提供模板与配图策略下拉选择。
