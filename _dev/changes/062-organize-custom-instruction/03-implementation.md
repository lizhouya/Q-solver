# 03-implementation — 实现过程记录

## 执行分工（Track C · balanced）
1. **双方案对撞规划**：Codex `gpt-6.2-sol / high`（`thread_id: 01a24111-3ed7-7d33-8772-5a6cac3d3e4a`）与本地融合，用户确认后启动归档与并行实现。
2. **后端实现（Codex `gpt-6.2-sol / low`，`thread_id: 01a24115-08fc-7bc3-9683-9428fc46e1a5`）**：
   - `pkg/questionbank/organize.go`：新增 `MaxOrganizeCustomInstructionRunes = 1000`、`OrganizeOptions`、`ValidateOrganizeCustomInstruction`、`(*Store).OrganizeSessionWithOptions`；保留 `OrganizeSession` / `RetryFailedSession` 兼容包装；非空补充要求经 `json.Marshal` 编码后作为独立 `llm.TextPart` 注入用户消息。
   - `pkg/questionbank/skill.go`：新增 `BuildOrganizePromptWithCustomInstruction(hasCustomInstruction bool)`，保留 `prompt.txt` 覆盖支持，并追加不可违背的系统级 JSON 契约、原始依据与防回显边界。
   - `app/questionbank.go`：新增 `QuestionBankOrganizeRequest` 与 `(*App).RunQuestionBankOrganize`，在封存分段前先校验长度上限；保留 `PrepareQuestionBankSegment` / `RetryFailedQuestionBankRecords` 为兼容包装。
   - `pkg/questionbank/skill_export_test.go` & `app/questionbank_test.go`：补充 Unicode 上限、封存前拦截、提示词分离与 `prompt.txt` 覆盖、失败重试、无持久化与不跨次残留等单测。
3. **前端实现（本地）**：
   - `frontend/src/services/api.js`：保留原有单参 API，新增 `runQuestionBankOrganize`。
   - `frontend/src/stores/questionbank.js`：新增内存临时 ref `exportCustomInstruction`、`setExportAutoOrganize` 与 `readValidatedCustomInstruction`；非空走 `runQuestionBankOrganize`，空输入保持原单参路径；受理后/关闭/重开/取消勾选模型整理/切换仅原稿/导出成功后清空；启动失败或同分段刷新草稿时保留；不写入 `ExportQuestionBankSegment` payload。
   - `frontend/src/components/QuestionBankExportModal.vue`：在 `.qb-skill-options` 下方新增多行输入框与 Unicode 码点计数（与校验一致去首尾空白，超 1000 标红，不使用原生 UTF-16 `maxlength`）；仅在勾选「调用模型整理」且待整理或存在可重试失败记录时展示；复选框绑定 `setExportAutoOrganize`。
   - `frontend/questionbank_history_regression_test.mjs`：补充完整行为与静态回归测试。
4. **独立评审与修复**：
   - Round 1/2（`gpt-6.2-sol / medium`，`thread_id: 01a2411a-51dd-71b0-b3fc-d89b8f38acb5`）：修复原生 `maxlength="1000"` 提前截断非 BMP 字符、补充系统提示防回显约束、增加 1000/1001 非 BMP 字符与 `reloadExportDraft` 回归测试。
   - Round 2/2（`gpt-6.2-sol / medium`，`thread_id: 01a2411d-3fd8-7f22-b4eb-ea865095ec97`）：修复取消勾选「调用模型整理」复选框未清空 `exportCustomInstruction` 的缺口（改为走 `setExportAutoOrganize`）、统一计数器与提交校验去首尾空白口径，并同步更新 `02-plan.md`。
