# Change 052 — 实施方案

## 涉及文件范围

- 后端：
  - `pkg/questionbank/types.go`（新增 `NextSegmentMeta` 结构）
  - `pkg/questionbank/store.go`（`Store` 支持 `SetNextSegmentMeta`/`NextSegmentMeta`，在 `ensureWritableLocked` 惰性建段时自动消费并写入 `Name`/`Company`/`Issuer`/`Type`/`NameCustomized`）
  - `app/questionbank.go`（`QuestionBankStatus` 增加 `NextSegment *questionbank.NextSegmentMeta`）
  - `app/questionbank_next_exam.go`（新增 `StartNextExamWithMeta(confirmed bool, meta questionbank.NextSegmentMeta)`，原 `StartNextExam(confirmed bool)` 保持完全兼容）
  - `pkg/questionbank/manage_and_concurrent_test.go` & `app/questionbank_manage_test.go`（新增下一套命名预设、惰性建段复用及导出草稿复用单测）
- 前端：
  - `frontend/src/services/api.js`（新增 `startNextExamWithMeta`，保留 `startNextExam`）
  - `frontend/src/stores/questionbank.js`（新增 `nextExamMeta` 状态与重置，`confirmStartNextExam` 在填写元数据时调用 `startNextExamWithMeta`、未填写时沿用 `startNextExam`）
  - `frontend/src/components/NextExamConfirm.vue`（增加简洁可选的下一套命名区：套题名称 + 单位/题型）
  - `frontend/src/components/QuestionBankPanel.vue`（顶部展示 `nextSegment` 预设提示）
  - `frontend/src/components/QuestionBankExportModal.vue`（极简化重构：合并整理/建议/进度卡片、默认折叠「单位/出题方/题型」、精简信息条、固定底部操作栏）
  - `frontend/questionbank_history_regression_test.mjs`（补充 Change 052 下一套命名传递与极简导出弹窗断言）
