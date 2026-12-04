# 05-rollback — 回滚预案

## 涉及文件清单（共 9 个业务/测试文件）
- `pkg/questionbank/organize.go`
- `pkg/questionbank/skill.go`
- `pkg/questionbank/skill_export_test.go`
- `app/questionbank.go`
- `app/questionbank_test.go`
- `frontend/src/services/api.js`
- `frontend/src/stores/questionbank.js`
- `frontend/src/components/QuestionBankExportModal.vue`
- `frontend/questionbank_history_regression_test.mjs`

## 回滚步骤
1. 本变更不修改持久化数据结构（`question-bank-preferences.json`、`session.json`）与 `go.mod`/`go.sum`，无数据迁移副作用。
2. 如需单独回滚，若工作区同时包含其他未提交变更（如 Change 059 共享了 `frontend/src/services/api.js`，Change 063 共享了 `pkg/questionbank/skill.go`、`frontend/src/stores/questionbank.js`、`frontend/src/components/QuestionBankExportModal.vue`），应按对应提交或差异块（`git revert` / `git checkout -p`）仅撤销 Change 062 相关代码块，避免覆盖其他未提交变更，再重跑 `npm --prefix frontend run build`、`go test ./...` 与前端回归测试即可。
