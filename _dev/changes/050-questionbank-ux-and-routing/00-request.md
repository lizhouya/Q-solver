# Change 050 — 笔试题库分段操作、导出与多模型整理全面优化

## 1. 需求背景

用户要求全面审计并优化笔试题库分段与导出保存相关前后端操作。经过代码与界面实测排查，发现 5 项高价值问题与体验缺口：

1. **后端 Bug — 无 Key 本地接口无法模型整理，且整理未接入多模型路由回退**：
   - `app/questionbank.go` 的 `questionBankExportConfigForLocked` 硬性拦截 `cfg.APIKey == ""`，导致 Ollama / CCR 等本地无 Key 模型无法使用“模型整理导出”；
   - `PrepareQuestionBankSegment`、`RetryFailedQuestionBankRecords`、`ExportQuestionBankSegment` 直接使用 `llm.NewProvider(cfg)`，遇到 429/5xx 无法走多模型主备回退。
2. **批量整理串行偏慢**：`pkg/questionbank/organize.go` 对 30+ 次提交逐条串行调用，耗时长；需引入有界小并发（默认 3 路 worker）同时保证取消语义与结果顺序确定性。
3. **前端「当前 / 上一分段」缺少直接「导出本段…」按钮**：面板里只能结束或清空，想导出当前/待恢复分段必须绕路。
4. **导出后缺少一键「打开文件夹」与「复制路径」**：最近导出结果仅展示不可点路径文本。
5. **历史分段缺少快捷重命名与安全删除，且面板背景透明穿透**：多个未导出分段均显示 `综合` 难区分，旧测试分段无法在应用内删除；弹窗背景透出底部水印。

## 2. 目标与边界

- **范围内**：
  - `app/questionbank.go` + `app/questionbank_open.go`（或并入 `app/questionbank.go`）：修复无 Key 本地模型校验、整理链路切换为 `llm.NewRoutedProvider(cfg, nil)`、新增 `OpenQuestionBankExportDirectory(dir)`、`RenameQuestionBankSession(id, name)`、`DeleteQuestionBankSession(id, confirmed)`；
  - `pkg/questionbank/organize.go` + `pkg/questionbank/store.go`：有界并发（3 workers）整理会话并保持记录顺序与状态落盘线程安全；新增 `RenameSession(id, name)` 与 `DeleteArchivedSession(id)`（禁止删除当前活动/待恢复分段）；
  - `frontend/src/services/api.js`、`frontend/src/stores/questionbank.js`、`frontend/src/components/QuestionBankPanel.vue`：补齐「导出本段…」「打开文件夹」「复制路径」、历史分段快捷重命名、归档分段内联二次确认删除（禁用 `confirm()`）、实底不穿透面板背景；
  - 完善后端与前端单元测试/回归测试。
- **范围外**：不修改 `main` 分支，不新增第三方依赖，未获授权不自动提交/推送/晋升稳定版。

## 3. 验收标准

1. Go 单元测试覆盖：无 Key 本地模型允许开启整理、`RouterProvider` 整理 429 回退、有界并发整理进度/取消/落盘正确、重命名与归档删除（禁止删除活动段）、打开导出目录路径合法性校验。
2. 前端全部回归测试（含新增题库优化断言）+ `pkg/mobile/web_dom_test.mjs` + `npm --prefix frontend run build` + `go test ./... -count=1` + `go vet ./...` + `go build ./...` + `go mod verify` + `git diff --check` 全通过。
3. 构建 `build/bin/testing/current/Q-Solver-candidate-change050.exe` 并核验 `v2.11.0`、SHA-256、稳定版与受保护文件零漂移；GUI 实测记为 `NEEDS_USER`。
