# Change 056 — 回滚预案

1. 还原 `pkg/questionbank/store.go`、`app/questionbank_next_exam.go`、`frontend/src/components/QuestionBankPanel.vue`、`frontend/src/components/NextExamConfirm.vue` 及对应测试文件即可完整回退。
2. 磁盘上已生成的空分段遵循既有 `session.json` v2 结构（`records: []`），旧版 `readSessionFromBase` 完全兼容读取，无数据迁移风险。
