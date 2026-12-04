# 实施方案 — 02

## 1. 方案概述

经 Antigravity × Codex（`gpt-6.2-sol / high`，thread `01a24060-b170-72f0-b284-253783afdf27`）双方案对撞并获用户批准，实施纯 Go 零 CGO 本地 RAG 知识库：
- 独立持久化配置 `<UserConfigDir>/Q-Solver/rag-settings.json` 与原子代际索引 `<UserConfigDir>/Q-Solver/rag-index/`，绝不保存明文 API Key（Embedding 通过 `ConnectionProfileID` 在运行时向 `ConfigManager` 动态解析）。
- 零新增 Go 依赖：标准库解析 `.md/.txt/.json/.csv/.docx`；`.pdf` 先纯 Go 文本提取，空/低密度页面在 Windows 上经 `Windows.Data.Pdf` + 本地 WinRT OCR 离线提取，不可用时标 `needs_model_parse` 供用户显式触发模型解析。
- 解题提词默认采用隐藏常驻 Windows PowerShell 5.1 WinRT Worker（`CREATE_NO_WINDOW` + Windows Job Object `KILL_ON_JOB_CLOSE`），支持 `auto` / `local_ocr` / `vlm`，`SolveModeFast` 仅限时走热 OCR + 本地 BM25。
- 检索片段仅注入 `Solver.Solve` 发送侧临时副本，不写入 `KeepContext` 历史；`<KnowledgeBaseRules>` 置于 `systemPrompt`，严格保护 `## 最终答案汇总` 契约与多模型路由。
- 前端三处联动：设置页「知识库」Tab、`NextExamConfirm.vue` 本场绑定与快捷导入、`TopBar.vue` 状态开关胶囊，以及 `SolveView.vue` 按轮展示命中摘要。

## 2. 分步实施计划

| 步骤 | 操作 | 涉及文件 | 预期产出 | 完成标志 |
|---|---|---|---|---|
| 0 | 事前归档与 WinRT 探针 | `_dev/changes/059-rag-knowledge-base/*`, `_dev/changes/INDEX.md` | 00/01/02 档案与探针结论 | 动业务代码前完成 |
| 1 | 后端 RAG 引擎与解题链路（Codex 委派） | `pkg/rag/*`, `pkg/domain/prompts.go`, `pkg/solution/solution.go`, `app/rag.go`, `app/app.go`, `app/solve.go` + 单测 | 完整后端能力与单测 | `go test ./pkg/rag/... ./pkg/solution/... ./pkg/domain/... ./app/...` 通过 |
| 2 | 前端 Store、三处入口与回归测试（Antigravity） | `frontend/src/services/api.js`, `stores/rag.js`, `RagSettingsPanel.vue`, `SettingsModal.vue`, `NextExamConfirm.vue`, `TopBar.vue`, `SolveView.vue`, `App.vue`, `frontend/rag_ui_regression_test.mjs` | 前端联动 UI 与回归测试 | 前端回归脚本与 Vite build 通过 |
| 3 | Wails 绑定、全量门禁与 Codex 隔离终审 | `frontend/wailsjs/*`（如需）, 全仓校验, `codex_review` | 通过全量门禁与独立终审 | 无阻断项，交付本地验收 |

## 3. 涉及业务源码的改动清单

- 新增：`pkg/rag/*.go`、`app/rag.go`、`app/rag_test.go`、`frontend/src/stores/rag.js`、`frontend/src/components/RagSettingsPanel.vue`、`frontend/rag_ui_regression_test.mjs`
- 修改：`pkg/domain/prompts.go`、`pkg/domain/prompts_test.go`、`pkg/solution/solution.go`、`pkg/solution/solution_test.go`、`app/app.go`、`app/solve.go`、`frontend/src/services/api.js`、`frontend/src/components/SettingsModal.vue`、`frontend/src/components/NextExamConfirm.vue`、`frontend/src/components/TopBar.vue`、`frontend/src/components/SolveView.vue`、`frontend/src/App.vue`
- 禁止改动：`go.mod`、`go.sum`、`main.go`、`pkg/mobile/*`、加密配置文件实际内容。

## 4. 测试与验证计划

- `go test ./... -count=1`、`go vet ./...`、`go build ./...`、`go mod verify`
- `node frontend/rag_ui_regression_test.mjs` 及既有前端回归测试、`npm --prefix frontend run build`
- 候选 Wails 构建（按 `CLAUDE.md` 6.1 节，不直接覆盖稳定版）与 `git diff --check`
- 独立只读 `codex_review`（最多 2 轮）
- 实机 GUI 验收（标注 `NEEDS_USER` 等待用户确认）

## 5. 回滚预案

- 未提交前可通过精准 `git checkout -- <file>` 与删除新增 `pkg/rag/`、`app/rag*.go`、前端新增文件完整回滚；用户本地 `<UserConfigDir>/Q-Solver/rag-settings.json` 与 `rag-index/` 独立存放，不影响原有配置与题库。

## 6. 风险与对策

| 风险 | 影响 | 对策 |
|---|---|---|
| OCR Worker 残留或弹窗抢焦 | 破坏 GhostMode 或泄漏子进程 | `CREATE_NO_WINDOW` + Job Object `KILL_ON_JOB_CLOSE` + `OnShutdown` 回收 + 超时强杀 |
| 恶意或超大文件导入 | OOM 或路径逃逸 | 跳过 symlink/junction，限制深度/大小/解压字节/文件数/块数 |
| RAG 失败阻断解题 | 影响笔试核心可用性 | 所有提词与检索限定超时，任何非取消错误自动降级放行正常解题 |
| KeepContext 历史污染 | 多轮 token 暴涨与串题 | RAG 片段仅写入 `Solver.Solve` 发送侧临时副本，不进入 `chatHistory` |
| 延迟事件串台 | 显示错误的命中或进度 | 事件绑定 `jobId` 与 `(epoch, sessionId, recordId)`，前端按当前目标校验 |


---

## 2026-12-04 架构级重构修订（临时知识库生命周期 + 多次便捷导入）

基于实机使用反馈，在提交 Change 059 前直接进行架构级重构（不打补丁）：

1. **长期参数与临时知识库分离**：
   - `rag-settings.json` 仅持久化检索参数（开关、提词模式、BM25/混合模式、Top-K、最大注入字符、Embedding 配置），不再持久化临时导入的 `sources`；加载旧配置时丢弃遗留 `sources`。
   - 临时知识库索引与向量纯内存承载；启动、退出与调用「清空临时知识库」时彻底删除磁盘上任何历史遗留的 `rag-index/` 缓存目录，保留用户的检索参数。
2. **单调 Revision + 可取消合并重建 + 移除即刻裁剪**：
   - `pkg/rag/service.go` 用单调递增 `revision` + 子任务 `jobCancel` + 单个合并工作协程取代阻塞式 `ErrIndexing` 拒单；连续多次 `AddPaths` 立即去重追加并平滑取消旧任务、复用 SHA-256 缓存，仅最新 `revision` 可发布进度/快照/错误。
   - `RemovePath` 同步生成裁剪后的活跃快照（剔除已移除来源文档、分块、BM25、向量与 `ModelText`），同时在 `query.go` 中以 `revision` 门控在途检索，杜绝已删除资料被发送给模型。
   - `ClearSources` 立即取消在途任务、清空内存来源与快照并物理清理 `rag-index/`。
3. **前端多次便捷选文件与随时清理**：
   - `rag.js` 将文件弹窗占用（`picking`）与后台索引（`indexing`）解耦；后台索引期间仍可继续多次添加文件/文件夹、单条移除或一键清空。
   - `RagSettingsPanel.vue` 明确临时知识库定位，修复原始反引号显示，支持持续追加与随时清空。
   - `NextExamConfirm.vue` 支持跨目录多次添加并展示逐条可删除的待导入清单，提供默认勾选的「清空上一场临时知识库」选项。
   - `TopBar.vue` 状态面板增加知识库快捷「清空」按钮。
4. **容量与全中文诊断**：
   - 实用上限提升至 `2000` 份文件、`50000` 个分块、单文件 `64 MiB`（纯文本 `32 MiB`），全部跳过/警告/错误提示改为简体中文。
