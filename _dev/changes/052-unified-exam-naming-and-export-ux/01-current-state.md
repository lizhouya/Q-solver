# Change 052 — 现状快照

1. `app/questionbank_next_exam.go` `StartNextExam(confirmed bool)` 仅封存当前分段并清理运行时上下文，不支持传入下一套分段命名元数据；`pkg/questionbank/store.go` `ensureWritableLocked()` 惰性创建新分段时固定使用 `(s.defaultCompany, "综合")`。
2. `frontend/src/components/NextExamConfirm.vue` 仅含确认提示与按钮，无法在切换下一套时录入套题名称或单位/题型。
3. `frontend/src/components/QuestionBankExportModal.vue` 采用单滚动表单，依次堆叠：含 24 位 hex ID 的概要栏、橙色整理开关卡、第二张橙色模型建议卡、常驻展开的 3 列元数据输入框、题库名称输入框及两行说明、导出位置及说明、预计输出卡片、随内容滚出视口的底部按钮，单屏高度溢出明显。
