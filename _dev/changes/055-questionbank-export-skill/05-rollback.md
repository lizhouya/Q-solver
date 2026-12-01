# Change 055 — 回滚预案

1. 代码回滚：还原 `pkg/questionbank/types.go`、`organize.go`、`export.go`、`app/questionbank.go`、`frontend/src/stores/questionbank.js`、`frontend/src/components/QuestionBankExportModal.vue`、`frontend/questionbank_history_regression_test.mjs`，删除新增的 `pkg/questionbank/skill.go`、`pkg/questionbank/skill_export_test.go` 与 `pkg/questionbank/skills/exam-bank-exporter/`。
2. 数据兼容：新增字段均为 `omitempty` 可选 JSON 字段，旧版本读取含新字段的 `session.json` 时 `encoding/json` 默认忽略未知字段，不影响既有题库记录。
3. 产物安全：候选版仅生成于 `build/bin/testing/current/Q-Solver-candidate-change055.exe`，根目录稳定版 `build/bin/Q-Solver.exe`（Change 054）不受影响。
