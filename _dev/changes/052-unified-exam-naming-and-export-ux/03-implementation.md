# Change 052 — 实现过程记录

状态：实现与自动验证完成，候选版 EXE 已构建，待用户 GUI 实机验收（未提交、未晋升稳定版）

## 变更文件清单

### 后端
1. [`pkg/questionbank/store.go`](../../../pkg/questionbank/store.go)
   - 新增 `NextSegmentMeta`（`Name`/`Company`/`Issuer`/`Type`）与 `SetNextSegmentMeta`/`NextSegmentMeta`。
   - `ensureWritableLocked()` 在惰性新建下一分段时自动消费 `nextMeta` 写入新分段的 `Name`/`Company`/`Issuer`/`Type`/`NameCustomized` 并清空预设，避免 0 记录空分段污染。
2. [`app/questionbank.go`](../../../app/questionbank.go)
   - `QuestionBankStatus` 增加 `NextSegment *questionbank.NextSegmentMeta`（`json:"nextSegment,omitempty"`），供前端在分段管理面板实时回显已预设的下一套名称。
3. [`app/questionbank_next_exam.go`](../../../app/questionbank_next_exam.go)
   - 新增 `StartNextExamWithMeta(confirmed bool, meta questionbank.NextSegmentMeta)`，封存当前分段并暂存下一套命名信息；保留 `StartNextExam(confirmed bool)` 完全兼容。

### 前端
4. [`frontend/src/services/api.js`](../../../frontend/src/services/api.js)
   - 新增 `startNextExamWithMeta(confirmed, meta)` 桥接调用，保留原有 `startNextExam`。
5. [`frontend/src/stores/questionbank.js`](../../../frontend/src/stores/questionbank.js)
   - 新增 `nextExamMeta` 响应式表单状态与 `status.nextSegment`；`confirmStartNextExam()` 在填写了任意命名字段时调用 `startNextExamWithMeta`，否则兼容走 `startNextExam`。
6. [`frontend/src/components/NextExamConfirm.vue`](../../../frontend/src/components/NextExamConfirm.vue)
   - 增加简洁可选的「下一套命名信息」区块（套题名称 + 招聘单位 + 题目类型，支持 Enter 快捷确认，留空也可直接开始），所填信息自动复用到分段管理与导出弹窗且导出时仍可修改。
7. [`frontend/src/components/QuestionBankPanel.vue`](../../../frontend/src/components/QuestionBankPanel.vue)
   - 顶部当前分段区增加 `下一套已预设：…` 状态提示条。
8. [`frontend/src/components/QuestionBankExportModal.vue`](../../../frontend/src/components/QuestionBankExportModal.vue)
   - 极简化重构（一屏清晰呈现）：
     - 顶部精简信息条（展示提交次数与时间胶囊，去除生硬的 24 位 hex ID）；
     - 突出「题库名称」主输入框（直接复用分段命名并可随时修改），「招聘单位 / 出题方 / 题型」默认折叠为标签摘要，点击「编辑单位 / 出题方 / 题型」一键展开（建议冲突时自动展开）；
     - 合并原双层橙色卡片为单一紧凑的「调用模型整理」卡片，集成状态徽标、进度条、取消整理、模型建议与失败恢复按钮；
     - 精简导出目录与预计输出，底部「取消 / 主按钮」固定常驻不随滚动消失。

### 测试
9. [`pkg/questionbank/manage_and_concurrent_test.go`](../../../pkg/questionbank/manage_and_concurrent_test.go)：新增 `TestNextSegmentMetaAppliedLazilyAndClearedOnce`。
10. [`app/questionbank_manage_test.go`](../../../app/questionbank_manage_test.go)：新增 `TestStartNextExamWithMetaReusedInExportDraft`。
11. [`frontend/questionbank_history_regression_test.mjs`](../../../frontend/questionbank_history_regression_test.mjs)：验证 `nextExamMeta` 传递与重置、`NextExamConfirm` 表单、`QuestionBankPanel` 预设回显与 `QuestionBankExportModal` 精简结构。
