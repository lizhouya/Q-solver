# Change 050 — 实现过程记录

状态：实现与自动验证完成，候选版 EXE 已构建，待用户 GUI 实机验收（未提交、未晋升稳定版）

## 变更文件清单

### 后端
1. [`pkg/questionbank/organize.go`](../../../pkg/questionbank/organize.go)
   - 将 `organizeSession` 重构为有界并发 worker 池（`maxOrganizeWorkers = 3`），使用 `workCtx, cancelWork := context.WithCancel(ctx)` 统一控制取消与致命落盘错误中止，消除无缓冲 channel 阻塞风险。
   - 保持 `progressMu` 锁内单调进度回调（`0..total`），取消时未完成/被取消记录保持待整理状态而不记为失败。
2. [`pkg/questionbank/store.go`](../../../pkg/questionbank/store.go)
   - 新增 `RenameSession(id, name string) (SessionInfo, error)`：校验分段 ID 与非空名称，更新并持久化分段显示名称（同时兼容当前分段与历史分段）。
   - 新增 `DeleteArchivedSession(id string) error`：仅允许删除已归档分段（`Ended` / `Exported` / `Discarded`），严禁删除活动或待恢复分段；物理清理分段目录并更新索引。
3. [`app/questionbank.go`](../../../app/questionbank.go)
   - 修复 `questionBankExportConfigForLocked`：改为校验 `BaseURL` 与 `Model` 非空，不再误拦截无 APIKey 的本地模型（如 Ollama / 本地 CCR）。
   - 新增 `organizeModelForProvider(provider, fallbackModel)`：对 `*llm.RouterProvider` 返回空字符串以尊重主/辅/备各路自持模型。
   - 将 `PrepareQuestionBankSegment`、`RetryFailedQuestionBankRecords`、`ExportCurrentQuestionBankSegment`、`ExportQuestionBankSession` 统一接入 `llm.NewRoutedProvider(cfg, a.handleLLMRouteDecision)`，使批量整理支持多模型编排与 429/401/5xx/超时自动回退。
4. [`app/questionbank_manage.go`](../../../app/questionbank_manage.go)（新增）
   - 新增 Wails 绑定方法 `RenameQuestionBankSession(id, name)`、`DeleteQuestionBankSession(id, confirmed)`、`OpenQuestionBankExportDirectory(dir)`（校验目录存在且为文件夹后再调用系统文件管理器打开）。

### 前端
5. [`frontend/src/services/api.js`](../../../frontend/src/services/api.js)
   - 新增 `renameQuestionBankSession`、`deleteQuestionBankSession`、`openQuestionBankExportDirectory` 桥接调用。
6. [`frontend/src/stores/questionbank.js`](../../../frontend/src/stores/questionbank.js)
   - 新增并导出 `renameSession`、`deleteArchivedSession`、`openExportDirectory`、`copyExportDirectory`。
7. [`frontend/src/components/QuestionBankPanel.vue`](../../../frontend/src/components/QuestionBankPanel.vue)
   - 当前分段操作区新增「导出本段…」主按钮（`v-if="bank.canExportCurrent"`），无需先封段或返回主界面即可直接打开导出确认弹窗。
   - 「最近导出结果」区域新增「打开文件夹」和「复制路径」快捷按钮。
   - 历史分段列表允许对 `paused` 分段直接点击「导出…」，并新增行内「重命名」输入条（Enter 保存 / Esc 取消）和已归档分段的「删除」行内二次确认条（严禁调用 `window.confirm()`，严禁删除活动/待恢复段）。
   - 面板背景改为实心 `background: var(--surface-popover);` 且遮罩增加 `backdrop-filter: blur(7px);`，消除底层水印透底问题。

### 测试
8. [`pkg/questionbank/manage_and_concurrent_test.go`](../../../pkg/questionbank/manage_and_concurrent_test.go)（新增）
   - 覆盖有界并发（`[2, 3]`）、单调进度回调、取消不标失败、活跃/归档分段重命名与持久化和仅允许删除归档分段。
9. [`app/questionbank_manage_test.go`](../../../app/questionbank_manage_test.go)（新增）
   - 覆盖无 Key 本地配置放行、缺 BaseURL/Model 拦截、`RouterProvider` 模型覆盖策略、`RenameQuestionBankSession` / `DeleteQuestionBankSession` 确认与边界校验、以及 `OpenQuestionBankExportDirectory` 路径校验。
10. [`frontend/questionbank_history_regression_test.mjs`](../../../frontend/questionbank_history_regression_test.mjs)
    - 扩展 Change 050 store 动作与 `QuestionBankPanel.vue` 模板/样式回归断言。
