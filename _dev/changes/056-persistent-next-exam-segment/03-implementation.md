# Change 056 — 实现记录

1. `pkg/questionbank/store.go`：
   - 抽出内部 `sealCurrentForNextLocked()` 并新增 `Store.PrepareNextSegmentWithMeta(meta NextSegmentMeta)`：
     - 未填写任何命名信息时沿用既有封存语义，100% 兼容 Change 021；
     - 填写了套题名称/招聘单位/出题方/题目类型时：先原子封存当前非空活动/待恢复分段，再立即在本地 `_记录/<id>/session.json` 生成并持久化已登记信息的 `Active` 空分段；若当前已是空分段则原地更新其登记信息并落盘，不产生冗余空目录；无当前分段或上段已结束/已导出/已清空时也支持直接建空分段。
   - `Store.DeleteCurrent()` 放开对非 `nil` 空分段的物理删除支持（仍严格校验运行中/未落盘/已导出/已清空等不安全状态），方便清理误建的空分段；`sealCurrentLocked()` 保持原有非空守卫不变。
2. `app/questionbank_next_exam.go`：
   - `StartNextExamResult` 新增可选字段 `NewSessionID`；`startNextExamLocked` 改为调用 `PrepareNextSegmentWithMeta`，在生成空分段后清空旧的最近导出展示并提示“下次截图将直接写入，重启不会丢失”。
3. `frontend/src/components/QuestionBankPanel.vue` & `frontend/src/components/NextExamConfirm.vue`：
   - 题库面板新增 `registeredEmptySessionHint`，当当前分段为 `0 次提交` 且处于 `active`/`paused` 状态时清晰展示已登记的套题名、单位、题型与持久化提示；
   - `NextExamConfirm.vue` 副标题更新为“立即生成已登记空分段，重启不丢失”。
4. 测试补充：
   - `pkg/questionbank/store_next_exam_test.go` 新增 `TestPrepareNextSegmentWithMetaPersistsEmptySegmentAcrossRestart`；
   - `app/questionbank_manage_test.go` 扩展 `TestStartNextExamWithMetaReusedInExportDraft` 覆盖重启恢复与首题同段写入；
   - `frontend/questionbank_history_regression_test.mjs` 新增空分段提示与确认弹窗文案断言。
