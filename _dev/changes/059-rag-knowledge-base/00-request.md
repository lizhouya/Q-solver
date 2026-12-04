# 变更请求 — 00

| 字段 | 值 |
|---|---|
| 变更编号 | `059-rag-knowledge-base` |
| 提出人 | User |
| 提出日期 | 2026-12-04 |
| 状态 | `进行中` |

## 1. 背景与问题

在求职笔试场景中，用户通常提前整理了岗位知识点笔记、复习资料、公司历年题库或 Q-Solver 导出的历史 Markdown 题库。当前 Q-Solver 仅支持导入单份 PDF 简历作为全局候选人背景，缺乏本地 RAG 知识库能力：无法在笔试开始前导入知识库文件或目录路径，也无法在截图解题时按题目内容检索相关片段供模型参考。

## 2. 目标

基于当前项目增加纯 Go 零 CGO 本地 RAG 知识库：
1. 笔试前支持导入单个/多个文件及整个文件夹（递归扫描），支持 `.md`、`.txt`、`.json`、`.csv`、`.docx`、`.pdf`；
2. 解题时支持本地优先混合提词（默认 Windows 原生 WinRT 离线 OCR，可选切换/回退 VLM 提词），并通过本地纯 Go BM25（中英文分词）+ 可选 OpenAI 兼容 Embedding 向量（RRF 融合）检索高相关知识片段；
3. 将检索片段仅注入当轮发送侧上下文，不污染 `KeepContext` 历史，不破坏 `## 最终答案汇总` 三列表格与多模型路由；
4. 前端提供三处联动：设置页「知识库」Tab、「开始下一套笔试」弹窗可选绑定与快捷导入、顶栏紧凑状态/开关胶囊，并在解题轮次展示脱敏命中摘要。

## 3. 验收标准

- [ ] 支持导入单/多文件与文件夹，安全跳过符号链接与超限文件，支持增量重建与原子索引落盘。（**2026-12-04 架构修订**：按实机反馈改为单场笔试临时纯内存索引，不落盘持久化来源，启动/退出/一键清空自动清理历史 `rag-index/` 缓存，支持跨目录多次追加与随时删除，详见 `02-plan.md` 修订章节。）
- [ ] 纯 Go 零依赖解析 `.md/.txt/.json/.csv/.docx`，`.pdf` 支持纯 Go 文本提取 + Windows `Windows.Data.Pdf`/WinRT OCR 离线兜底 + 扫描件显式手动模型解析。
- [ ] 默认离线 BM25 中英混合检索准确；开启 Embedding 混合模式时复用加密配置中的 `ConnectionProfileID`（不落明文 Key），故障自动降级 BM25。
- [ ] 截图解题时检索片段仅注入发送侧当前轮，不写入 `KeepContext` 历史；RAG 失败或超时绝不阻断解题；`SolveModeFast` 仅允许限时热 OCR + 本地 BM25；`CancelSolve` 可取消提词/检索。
- [ ] 设置页「知识库」Tab、`NextExamConfirm.vue`、`TopBar.vue` 与 `SolveView.vue` 联动正常，命中/进度事件按 `jobId` / `(sessionId, recordId, epoch)` 防串台。
- [ ] `go test ./...`、`go vet ./...`、`go build ./...`、前端回归与 Vite build、Wails 绑定与构建均通过；`go.mod` / `go.sum` 零新增外部依赖。

## 4. 非目标 / 明确不做

- 不引入 CGO（如 `mattn/go-sqlite3`）或外部向量数据库服务。
- 不修改 `main` 分支，不自动执行 `git commit` / `git push` / `release`。
- 不在导入阶段未经用户显式操作擅自调用 LLM 接口解析扫描 PDF。
- 不修改 Mobile 输出协议或破坏既有答案复制与题库归档契约。

## 5. 影响面预估

- 后端新增：`pkg/rag/*`、`app/rag.go`、`app/rag_test.go`
- 后端修改：`pkg/domain/prompts.go`、`pkg/solution/solution.go`、`app/app.go`、`app/solve.go` 及相关测试
- 前端新增：`frontend/src/stores/rag.js`、`frontend/src/components/RagSettingsPanel.vue`、`frontend/rag_ui_regression_test.mjs`
- 前端修改：`frontend/src/services/api.js`、`frontend/src/components/SettingsModal.vue`、`frontend/src/components/NextExamConfirm.vue`、`frontend/src/components/TopBar.vue`、`frontend/src/components/SolveView.vue`、`frontend/src/App.vue`
- 潜在风险：Windows WinRT OCR 进程回收、GhostMode 防抢焦、大文件/恶意 zip-bomb、Embedding 端点异常与延迟事件串台。

## 6. 附带约束

- 遵守 `AGENTS.md` 与 `CLAUDE.md`：事前归档、双提交边界、零密钥泄露、构建产物生命周期治理。
