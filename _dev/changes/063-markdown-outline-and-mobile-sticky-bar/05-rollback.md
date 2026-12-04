# 05-rollback — 回滚预案

## 涉及文件清单
- Markdown 模板与离线校验：`pkg/questionbank/skills/exam-bank-exporter/templates/{standard,compact-review,english-speaking}.md.tmpl`、`pkg/questionbank/skills/exam-bank-exporter/scripts/validate_export.mjs`、`pkg/questionbank/skill.go`、`pkg/questionbank/skill_export_test.go`、`pkg/questionbank/segment_test.go`
- 手机同步端：`pkg/mobile/state.go`、`pkg/mobile/bridge.go`、`pkg/mobile/bridge_server_test.go`、`pkg/mobile/web/index.html`、`pkg/mobile/web_dom_test.mjs`、`app/mobile.go`、`app/mobile_test.go`、`app/routing_test.go`
- Change 062 架构收拢：`frontend/src/stores/questionbank.js`、`frontend/src/components/QuestionBankExportModal.vue`、`frontend/questionbank_history_regression_test.mjs`

## 回滚步骤
1. 本变更新增的 JSON 字段（`ShortcutHint.id` / `primary`）均为 `omitempty` 可选字段，不破坏持久化数据与旧快照兼容性。
2. 若需单独回滚 Change 063，请按提交（`git revert`）或针对与 Change 062 共享的文件（`skill.go`、`questionbank.js`、`QuestionBankExportModal.vue`、`questionbank_history_regression_test.mjs`）按差异块（`git checkout -p`）撤销，避免影响工作区中的 Change 059 / 062。
