# 01-current-state — 动手前现状快照

## 仓库与工作区现状
- 分支：`dev/qsolver-custom`
- 最近提交：`c77b6f2`（Change 060 & 061 治理记录）、`e7cb78f`（Change 060 & 061 功能修复）
- 工作区未提交资产：仅 Change 059（RAG 知识库）相关文件，与本 Change 062 涉及文件完全不相交。

## 相关代码现状
1. **前端 UI**（`frontend/src/components/QuestionBankExportModal.vue`）：
   - `.qb-mode-card` 内勾选 `bank.exportDraft.autoOrganize` 后显示 `.qb-skill-options`（包含 `整理模板（Skill）` 与 `配图策略` 两个下拉框）。
   - 无自定义单次整理要求输入框。
2. **前端状态与 API**（`frontend/src/stores/questionbank.js`、`frontend/src/services/api.js`）：
   - `prepareExport()` 调用 `api.prepareQuestionBankSegment(exportDraft.sessionId)`；
   - `retryFailedExport()` 调用 `api.retryFailedQuestionBankRecords(exportDraft.sessionId)`；
   - `performExport()` 调用 `api.exportQuestionBankSegment(request)`（仅本地渲染，不再调用模型）。
   - `frontend/questionbank_history_regression_test.mjs` 第 562 行静态断言 `retryFailedQuestionBankRecords` 签名，且现有行为用例断言无自定义参数时调用 `['prepare', id]` / `['retry-failed', id]`。
3. **后端应用层**（`app/questionbank.go`）：
   - `PrepareQuestionBankSegment(sessionID string) error` 与 `RetryFailedQuestionBankRecords(sessionID string) error` 均调用 `startQuestionBankOrganizeLocked(targetID, cfg, provider, retryFailedOnly)`，无可选整理选项参数。
4. **后端整理引擎与 Prompt**（`pkg/questionbank/organize.go`、`pkg/questionbank/skill.go`）：
   - `Store.OrganizeSession` / `Store.RetryFailedSession` 调用内部 `organizeSession` -> `organizeMessages`，系统提示来自 `defaultExportSkill().BuildOrganizePrompt()`（支持 `prompt.txt` 覆盖）。
   - 无单次 `OrganizeOptions` 或用户补充要求注入机制。
