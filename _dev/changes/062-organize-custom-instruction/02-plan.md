# 02-plan — 实施方案

## 1. 架构与接口契约（双方案对撞融合）
- **后端应用层（`app/questionbank.go`）**：
  - 新增 `QuestionBankOrganizeRequest`：`SessionID string` (`sessionId`)、`CustomInstruction string` (`customInstruction,omitempty`)、`RetryFailedOnly bool` (`retryFailedOnly,omitempty`)。
  - 新增导出方法 `(*App).RunQuestionBankOrganize(request QuestionBankOrganizeRequest) error`：
    - 先 trim 并校验 `len([]rune(customInstruction)) <= 1000`（超限在封存分段前直接返回错误，不封存、不启动后台整理）。
    - 复用现有锁、目标校验、封存与后台 worker，将 `questionbank.OrganizeOptions{CustomInstruction, RetryFailedOnly}` 传给 `Store.OrganizeSessionWithOptions`。
  - 保留 `PrepareQuestionBankSegment(sessionID string)` 和 `RetryFailedQuestionBankRecords(sessionID string)` 为兼容包装，调用 `RunQuestionBankOrganize`。
- **后端整理与 Prompt（`pkg/questionbank/organize.go`、`pkg/questionbank/skill.go`）**：
  - 新增 `OrganizeOptions{ CustomInstruction string, RetryFailedOnly bool }`、`MaxOrganizeCustomInstructionRunes = 1000` 及 `(*Store).OrganizeSessionWithOptions(ctx, id, provider, model, opts, onProgress)`。
  - `OrganizeSession` / `RetryFailedSession` 保留原签名并委托给 `OrganizeSessionWithOptions`。
  - `skill.go` 新增 `BuildOrganizePromptWithCustomInstruction(hasCustomInstruction bool) string`（或固定系统级边界段）：在 `BuildOrganizePrompt()`（含 `prompt.txt` 覆盖）之后追加不可违背边界说明——用户补充要求仅可在严格遵守既有 JSON 结构、必填字段、原图序号与事实依据的前提下调整整理侧重点/表述粒度。
  - `organizeMessages` 在 `customInstruction != ""` 时将其以 JSON 字符串编码后的独立 `llm.TextPart` 附入用户消息，避免直接拼接破坏系统提示。
  - 不持久化到偏好、分段 JSON、导出请求或日志。
- **前端（`frontend/src/services/api.js`、`frontend/src/stores/questionbank.js`、`frontend/src/components/QuestionBankExportModal.vue`）**：
  - `api.js` 保留原 `prepareQuestionBankSegment` / `retryFailedQuestionBankRecords`，新增 `runQuestionBankOrganize: (request) => callApp('RunQuestionBankOrganize', request)`。
  - `stores/questionbank.js` 新增内存临时 ref `exportCustomInstruction`（上限 1000 字）：
    - `prepareExport()` / `retryFailedExport()`：若 trimmed 非空则调用 `api.runQuestionBankOrganize({ sessionId, customInstruction, retryFailedOnly })`；若为空则继续走原单参调用（兼容所有历史测试与绑定）。
    - 受理成功后清空 `exportCustomInstruction`；若启动报错/被拒绝则保留输入；`openExport`、`closeExport`、`useRawOnlyExport`、成功 `performExport` 时清空；`reloadExportDraft` 时保留未发送输入。
    - `performExport` 导出的 request 不包含 `customInstruction`。
  - `QuestionBankExportModal.vue`：在 `.qb-skill-options` 下方渲染可选 textarea，仅在 `bank.exportDraft.autoOrganize && (organizeOutcome === 'pending' || bank.exportDraft.failedOrganize > 0)` 时显示，按 Unicode 码点计数（与提交校验一致去首尾空白），超 1000 字标红并在提交时拦截，不使用原生 UTF-16 `maxlength="1000"`，并联动 `formLocked` 与取消勾选 `autoOrganize` 清空逻辑。

## 2. 文件边界（与 Change 059 完全隔离）
- 后端（Codex 负责）：`pkg/questionbank/organize.go`、`pkg/questionbank/skill.go`、`pkg/questionbank/skill_export_test.go`、`app/questionbank.go`、`app/questionbank_test.go`
- 前端（Antigravity 负责）：`frontend/src/services/api.js`、`frontend/src/stores/questionbank.js`、`frontend/src/components/QuestionBankExportModal.vue`、`frontend/questionbank_history_regression_test.mjs`
- 治理文档：`_dev/changes/062-organize-custom-instruction/*`、`_dev/changes/INDEX.md`

## 3. 风险与回滚
- 风险：用户填写过长或指令注入影响模型 JSON 格式；通过 1000 字上限、系统级结构契约边界、JSON 编码独立文本段以及 `parseOrganizedResult` 既有校验门禁兜底。
- 回滚：见 `05-rollback.md`，仅涉及上述 9 个文件，不影响数据结构与既有持久化文件。
