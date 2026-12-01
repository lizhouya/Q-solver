# Change 056 — 现状快照

- 分支：`dev/qsolver-custom`，当前基线提交 `5b98fa1`（工作区含未提交的 Change 055 预期改动）。
- 当前实现：
  - `app/questionbank_next_exam.go`：`startNextExamLocked` 先调用 `b.store.SealCurrentForNext()`（在 `s.current == nil` 或 `len(Records) == 0` 时直接返回“当前分段暂无记录”错误），再调用 `b.store.SetNextSegmentMeta(meta)` 仅将命名信息存放在 `Store.nextMeta` 内存中。
  - `pkg/questionbank/store.go`：`Store.nextMeta` 未持久化；`Store.DeleteCurrent()` 在 `len(s.current.Records) == 0` 时拒绝删除。
  - `app/questionbank.go`：`loadQuestionBank()` 启动时会扫描 `store.List()` 并自动 `store.Open` 最新一个 `Active`/`Paused` 分段，且 `readSessionFromBase` 本身已合法支持 `Records: []`。
  - `frontend/src/components/QuestionBankPanel.vue` 与 `NextExamConfirm.vue`：仅展示内存态 `nextSegmentLabel`，尚无“已登记空分段”重启持久提示。
