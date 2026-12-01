# Change 056 — 实施方案

1. **后端持久化空分段创建（`pkg/questionbank/store.go`、`app/questionbank_next_exam.go`）**：
   - 新增 `Store.PrepareNextSegmentWithMeta(meta NextSegmentMeta) (SealForNextResult, *Session, error)`：
     - 校验写入安全（`ensureWriteAllowedLocked`、`!dirty`、`pending` 为空、无 `Running` 记录）与 `normalizeNextSegmentMeta`。
     - 若 `cleaned.IsEmpty()`：沿用既有 `SealCurrentForNext()` 语义并清空 `nextMeta`，完全保持 Change 021 行为兼容。
     - 若 `!cleaned.IsEmpty()`：
       - 若 `s.current` 为非空 `Active`/`Paused` 分段：先原子封存为 `Ended` 并落盘；
       - 若 `s.current` 为空 `Active`/`Paused` 分段（`len(Records) == 0`）：原地更新其 `Name`/`Company`/`Issuer`/`Type`/`NameCustomized`/`State=Active` 并原子落盘；
       - 其余情况（`s.current == nil` 或已 `Ended`/`Exported`/`Discarded` 或刚封存完旧段）：立即调用 `createCurrentWithMetaLocked` 创建并原子落盘新的 `Active` 空分段；
       - 清空内存 `s.nextMeta`。
   - `Store.DeleteCurrent()` 允许删除已落盘且 `s.current != nil` 的空分段（`Active`/`Paused`/`Ended`），仍拒绝 `s.current == nil`、运行中、未落盘、已导出、已清空等状态。
   - `app/questionbank_next_exam.go`：`startNextExamLocked` 改用 `b.store.PrepareNextSegmentWithMeta(meta)`，返回新 `NewSessionID`（可选 `omitempty` 字段）并给出准确的状态提示。

2. **前端提示与回归测试（`frontend/src/components/QuestionBankPanel.vue`、`NextExamConfirm.vue`、`frontend/questionbank_history_regression_test.mjs`、`app/questionbank_manage_test.go`、`pkg/questionbank/store_next_exam_test.go`）**：
   - `QuestionBankPanel.vue`：当当前分段处于 `active`/`paused` 且 `count === 0` 时显示清晰的状态提示条（含单位/题型与“下一次截图解题将直接写入本分段，重启不会丢失”）。
   - `NextExamConfirm.vue`：更新副标题说明为“立即生成已登记空分段，重启不丢失”。
   - 新增单元测试覆盖：
     - 有记录时登记下一套 → 旧段封存 + 新空段立即落盘；
     - 无当前分段时直接登记下一套 → 立即生成空段；
     - 重启 `NewStore` + `loadQuestionBank` 恢复空段 → 首题写入同一分段 ID → 导出草稿复用登记信息；
     - 连续在空段上重新登记信息 → 原地更新不产生冗余空目录；
     - 「清空本段」物理删除误建空分段。
