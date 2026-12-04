# 现状快照 — 01

## 1. 涉及文件清单

| 文件 | 当前职责摘要 | 关键符号 | 备注 |
|---|---|---|---|
| `app/app.go` | 应用装配、生命周期与配置订阅 | `App`, `Startup`, `OnShutdown` | 无 `ragService` |
| `app/solve.go` | 截图缓冲、解题任务调度与 `solveInternal` | `solveInternal`, `CancelSolve`, `SolveModeFast` | 构造 `solution.Request` |
| `pkg/solution/solution.go` | 构建系统/用户消息、多轮上下文管理与流式调用 | `Request`, `Solver.Solve`, `buildSystemPrompt` | 无 RAG 发送侧注入 |
| `pkg/domain/prompts.go` | 统一系统规范与场景提示词 | `GetSystemBehaviorPrompt` | 无 `<KnowledgeBaseRules>` |
| `pkg/config/manager.go` | 加密读写 `<UserConfigDir>/Q-Solver/config` | `ConfigManager`, `ConnectionProfiles` | 持有 API Key，前端 `GetSettings` 已脱敏 |
| `app/questionbank.go` | 独立配置 `questionbank-settings.json` 与题库目录管理 | `bankPreferencesPath` | 独立配置存储先例 |
| `app/questionbank_next_exam.go` | 开始下一套笔试封存与清理 | `StartNextExamWithMeta` | 无知识库绑定 |
| `frontend/src/services/api.js` | Wails Go bindings 封装 | `callApp`, `api` | 需增补 RAG 方法 |
| `frontend/src/components/SettingsModal.vue` | 设置弹窗多 Tab 容器 | `ui.activeTab` | 当前 7 个 Tab |
| `frontend/src/components/NextExamConfirm.vue` | 开始下一套笔试确认弹窗 | `questionBank.nextExamMeta` | 可扩展本场知识库区块 |
| `frontend/src/components/TopBar.vue` | 顶栏胶囊与状态弹窗 | `routing-mode-pill`, `status-panel` | 可新增知识库胶囊 |
| `frontend/src/components/SolveView.vue` | 解题主界面与轮次展示 | `solution.currentRounds` | 可展示轮次 RAG 命中标签 |
| `frontend/src/App.vue` | 全局事件绑定与弹窗挂载 | `initEvents`, `open-settings` | 需接入 `ragStore` |

## 2. 关键代码现状

- `pkg/solution/solution.go`：`Solver.Solve` 直接将 `currentUserMsg` 同时用于发送与 `KeepContext` 历史持久化。
- `app/solve.go`：`solveInternal` 在 `a.solver.Solve` 之前仅构造 `NumberingContext` 与 `QuestionTypeContext`。
- `pkg/llm/openai.go`：已使用 `github.com/openai/openai-go v1.12.0` 与自定义 HTTP Transport（`pkg/llm/connection_transport.go`）。

## 3. 相关配置

- 加密配置位于 `<UserConfigDir>/Q-Solver/config`（所有 API Key 状态按 `SET`/`NOT SET` 管理，绝不落盘明文）。
- 题库偏好位于 `<UserConfigDir>/Q-Solver/questionbank-settings.json`。

## 4. 依赖与构建现状

- 分支：`dev/qsolver-custom`，工作区 clean。
- `go.mod`：Go `1.25.0`，Wails `v2.11.0`，纯 Go 依赖、无 CGO（Windows `-race` 历史环境 `0xc0000139` 阻塞）。
- 本机只读 WinRT OCR 探针实测通过（291ms）：`LANGS=en-US,zh-Hans-CN`、`MAXDIM=10000`、`ENGINE=True`，`Windows.Data.Pdf.PdfDocument` 可加载。

## 5. 运行行为现状

- 笔试流程支持截图（`F8`）、发送（`Ctrl+J`）、快速发送（`Ctrl+Shift+J`）、中断（`Ctrl+Shift+X`）、隐身模式（`F9`）、开始下一套（`Ctrl+Shift+N`）。

## 6. 已知现状问题

- Windows `-race` 环境历史阻塞（`0xc0000139`）；`frontend/wailsjs/go/models.ts` 历史存在尾随空白基线问题。
