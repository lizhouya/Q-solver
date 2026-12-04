# 实现记录 — 03

## 时间线与分工

1. **2026-12-04 需求对齐与双方案对撞**：
   - 用户确认 4 项核心偏好：本地优先混合提词（Windows 原生 WinRT OCR + 可选 VLM 回退）、纯 Go 零 CGO 本地 BM25 + 可选 OpenAI 兼容 Embedding 混合（RRF）、支持 `.md/.txt/.json/.csv/.docx/.pdf` 及单/多文件与文件夹递归导入、前端三处入口联动。
   - 本机 WinRT 探针通过（291ms）：`LANGS=en-US,zh-Hans-CN`、`MAXDIM=10000`、`ENGINE=True`，`Windows.Data.Pdf.PdfDocument` 可加载。
   - 完成双方案对撞（`codex_ask`，`gpt-6.2-sol / high`，thread `01a24060-b170-72f0-b284-253783afdf27`）并获用户批准。
   - 建立 Change 059 事前归档并登记 `_dev/changes/INDEX.md`。

2. **后端实施（委派 Codex · `dual_plan`）**：
   - 模型与线程：`gpt-6.2-sol / low`，thread `01a24069-41b6-7783-9a6d-b0405c1cc14f`。
   - 新增 `pkg/rag/`（17 个业务文件 + 3 个测试文件）：多格式解析、安全限额扫描、结构化分块、中英混合分词、Okapi BM25、可选 OpenAI 兼容 Embedding 与 RRF 融合、常驻隐藏 Windows WinRT OCR Worker（`CREATE_NO_WINDOW` + Job Object `KILL_ON_JOB_CLOSE`）、非 Windows 桩实现、原子代际索引持久化。
   - 修改 `pkg/domain/prompts.go`（新增 `<KnowledgeBaseRules>`）、`pkg/solution/solution.go`（仅在发送侧临时副本注入 `<KnowledgeBaseContext>`，不污染 `KeepContext` 历史）、`app/app.go`、`app/solve.go`，新增 `app/rag.go`（12 个 Wails 接口）与 `app/rag_test.go`。

3. **前端实施（Antigravity 本地）**：
   - 修改 `frontend/src/services/api.js`（接入 12 个 RAG Wails 接口）。
   - 新增 `frontend/src/stores/rag.js`、`frontend/src/components/RagSettingsPanel.vue`、`frontend/rag_ui_regression_test.mjs`。
   - 修改 `SettingsModal.vue`（新增「知识库」Tab 与统一保存兼容）、`NextExamConfirm.vue`（本场笔试知识库快捷导入与本地草稿开关）、`TopBar.vue`（顶栏知识库状态/开关胶囊与状态栏行）、`SolveView.vue`（按轮次展示可展开 RAG 命中标签）、`App.vue`（事件订阅、卸载清理与 `request-start` 清理旧命中）。

4. **联调收口与第 1 轮隔离终审修复**：
   - 隔离终审（`codex_review` 第 1/2 轮，`gpt-6.2-sol / low`，thread `01a24086-6c4f-77a0-b07b-bd9b29094ba9`）发现 6 项挡上线问题与 2 项建议，已全部修复：
     1. `pkg/rag/query.go`：Fast 模式使用独立 goroutine + `select <-ctx.Done()` 硬隔离 1200ms 截止时间。
     2. `pkg/rag/ocr*.go` & `pkg/rag/index.go`：PDF 离线 OCR 改为直接传递已校验哈希的 `[]byte` 给 WinRT `InMemoryRandomAccessStream`（`PdfDocument.LoadFromStreamAsync`），彻底消除路径二次打开 TOCTOU。
     3. `pkg/rag/parser.go`：用流式有界 `parseBoundedJSON` 替代 `json.Indent`，消除深层嵌套 JSON 内存放大风险。
     4. `pkg/rag/embedding.go` / `store.go` / `hybrid.go` / `index.go` / `query.go` / `app/rag.go`：支持空 `embeddingProfileId` 复用当前主连接，并在 `diskVectors` 记录规范化 `ResolvedEndpoint`，连接切换或改地址后自动失配降级 BM25。
     5. `frontend/src/components/NextExamConfirm.vue`：使用 `localRagEnabled` 本地草稿，仅在确认开始下一套成功关闭弹窗时才写入全局开关，取消弹窗零副作用，同时保留原有确认点击绑定兼容全部既有回归测试。
     6. `app/solve.go`、`frontend/src/stores/rag.js`、`frontend/src/App.vue`：关闭知识库后重试时后端下发清空事件、前端在 `request-start` 同步清除旧命中记录；并在索引 `done` 终态清空进度条显示。

5. **第 2 轮隔离终审与最终收口**：
   - 隔离终审（`codex_review` 第 2/2 轮，`gpt-6.2-sol / low`，thread `01a24092-9b8c-7633-b9eb-bcb95ad0cc97`）确认前 4 项修复生效，并补充指出 3 项边界与 1 项建议，均已完成最终收口：
     1. `pkg/rag/embedding.go` / `index.go` / `query.go`：拆分 `embeddingVectorsWithEndpoint`，缓存匹配与实际 HTTP 请求复用同一次解析出的 `(profile, targetURL)`，消除并发切配置二次解析竞态。
     2. `frontend/src/components/NextExamConfirm.vue`：提交中按 Esc/点遮罩时忽略取消置位；弹窗内「选择文件 / 选择文件夹」改为本地 `pendingImportPaths` 暂存，仅在确认开始下一套成功后才持久化入库并应用开关，取消弹窗 100% 零全局副作用。
     3. `pkg/rag/parser.go`：`parseBoundedJSON` 在 EOF 校验容器栈为空且恰好 1 个顶层值，拒绝截断 JSON。


## 2026-12-04 临时知识库架构重构补充
- **后端重构（Codex `gpt-6.2-sol / low`，`thread_id: 01a2417e-f77a-78d2-8467-01413c5a8600`）**：
  - 将 `rag-settings.json` 收敛为纯检索偏好持久化，启动/清空/退出时通过 `purgeIndexDir` 彻底清理遗留 `rag-index/` 磁盘缓存，当前场次知识库纯内存承载。
  - 引入单调 `revision`、`jobCancel` 与单合并工作协程 `rebuildWorker`，连续多次 `AddPaths`、`RemovePath`、`ClearSources` 均不再触发 `ErrIndexing` 拒单。
  - `RemovePath` 同步生成裁剪快照（文档、分块、BM25、向量与 `ModelText`），`query.go` 增补 `liveHitsLocked` 与 `StillValidForSolve(rev, generation, hits)`，在发送模型前复核失效命中。
  - 上限提升为 `2000` 文件 / `50000` 分块 / `64 MiB` 单文件 / `32 MiB` 纯文本，全部跳过与错误提示简体中文化。
- **前端重构（本地）**：
  - `rag.js` 解耦 `picking`/`mutating` 与 `indexing`，后台索引期间可持续追加文件、单条移除或一键清空；按 `revision` 严格过滤过期状态/进度（含 `revision: 0`），并引入 `previewSeq` 防异步试检索残留。
  - `RagSettingsPanel.vue` 明确临时知识库定位，修复原始反引号，提供随时可点的「添加文件」「添加文件夹」「清空临时知识库」。
  - `NextExamConfirm.vue` 支持跨目录多次添加与逐条可删除待导入清单，并默认勾选「清空上一场临时知识库」。
  - `TopBar.vue` 状态面板增加快捷「清空」按钮。
