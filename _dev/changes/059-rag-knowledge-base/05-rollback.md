# 回滚预案与执行记录 — 05

## 回滚条件
- 若 RAG 引擎引入解题回归、焦点异常、子进程泄漏或构建失败且无法及时修复，则执行回滚。

## 回滚步骤
1. 移除新增目录与文件：`pkg/rag/`、`app/rag.go`、`app/rag_test.go`、`frontend/src/stores/rag.js`、`frontend/src/components/RagSettingsPanel.vue`、`frontend/rag_ui_regression_test.mjs`。
2. 恢复已修改的既有业务文件（`pkg/domain/prompts.go`、`pkg/solution/solution.go`、`app/app.go`、`app/solve.go`、前端对应文件）。
3. 核验 `go test ./...` 与 `npm --prefix frontend run build` 恢复基线通过。
4. 用户数据目录下独立的 `rag-settings.json` 与 `rag-index/` 可安全删除，不影响加密 `config` 与既有题库。

## 回滚执行记录
尚未触发回滚。
