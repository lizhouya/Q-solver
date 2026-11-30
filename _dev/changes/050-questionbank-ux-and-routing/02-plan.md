# Change 050 — 实施方案

## 1. 后端能力与修复（`pkg/questionbank` + `app`）

1. **修复无 Key 整理拦截并接入多模型回退（`app/questionbank.go`）**：
   - `questionBankExportConfigForLocked` 改为检查 `strings.TrimSpace(cfg.BaseURL) == "" || strings.TrimSpace(cfg.Model) == ""`（本地 Ollama/CCR 无 Key 合法通行）；
   - `PrepareQuestionBankSegment`、`RetryFailedQuestionBankRecords` 及导出整理分支使用 `llm.NewRoutedProvider(cfg, nil)`，并在整理调用时传 `""`（由各路由通道使用自身已配置的模型），从而在 429/401/5xx/超时时自动回退辅模型与备用模型。
2. **有界并发整理（`pkg/questionbank/organize.go`）**：
   - `organizeSession` 将待整理记录分发给最多 `3` 个并发 worker（受 `ctx` 控制，可随时中断），每条结果回到互斥锁保护的 `store` 写入并推进 `Progress`；保留失败归因、取消不记失败与落盘原子性。
3. **分段重命名与归档删除（`pkg/questionbank/store.go` + `app/questionbank.go`）**：
   - `Store.RenameSession(id, name)`：校验名称非空且长度 <= 120 字符，更新 `session.Name` 并置 `NameCustomized = true` 后落盘；
   - `Store.DeleteArchivedSession(id)`：仅允许删除已结束/已导出/已清空的非当前归档分段（严禁删除活动或待恢复的当前分段），物理删除其会话目录，不影响已导出的外部题库文件；
   - `App.RenameQuestionBankSession(id, name)`、`App.DeleteQuestionBankSession(id, confirmed)`、`App.OpenQuestionBankExportDirectory(dir)`（仅允许打开已存在的本地目录，不执行任意命令）。

## 2. 前端题库面板体验升级（`frontend/src`）

1. **`frontend/src/services/api.js` & `frontend/src/stores/questionbank.js`**：
   - 接入 `renameQuestionBankSession`、`deleteQuestionBankSession`、`openQuestionBankExportDirectory`；
   - 在 `useQuestionBankStore` 中提供 `renameSession(id, name)`、`deleteArchivedSession(id, confirmed)`、`openExportDirectory(dir)`、`copyExportDirectory(dir)`。
2. **`frontend/src/components/QuestionBankPanel.vue`**：
   - 「当前 / 上一分段」操作栏新增 **`导出本段…`**（`v-if="bank.canExportCurrent"`，调用 `bank.openExportCurrent`）；
   - 「最近导出结果」新增 **`打开文件夹`** 与 **`复制路径`** 按钮；
   - 历史分段卡片：
     - 标题旁新增轻量 **`重命名`** 入口（行内编辑输入框 + 保存/取消，支持回车保存、ESC 取消）；
     - 归档状态（`ended` / `exported` / `discarded` 且非后台当前段）新增 **`删除`**（内联二次确认条，绝不使用 `confirm()`）；
     - 后台当前段（`paused` 且 `count > 0`）右侧同样补上 **`导出…`** 入口。
   - `.qb-panel` 背景改为实底 `var(--surface-popover)`，彻底消除底部水印穿透。

## 3. 测试与构建

- 新增 `pkg/questionbank/organize_concurrent_test.go` / `app/questionbank_ux_test.go` 单元测试；
- 扩展前端题库回归测试，验证全部 Go/Node/Vite 检查，构建 `Q-Solver-candidate-change050.exe`。
