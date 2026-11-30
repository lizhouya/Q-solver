# Change 052 — 变更请求：套题命名全流程复用与导出弹窗极简化重构

## 1. 背景与用户反馈（2026-11-30 实机截图反馈）

1. **命名信息打通复用**：用户希望在点击「开始下一套」切换进入下一分段时即可填写新套题的命名相关信息（套题名 / 单位 / 题型，可选不阻塞），后续在题库面板展示及「导出题库」弹窗中直接复用该命名信息，且导出时依然支持修改。
2. **导出弹窗简洁明了重构**：当前「导出题库」弹窗垂直堆叠过多（内部十六进制 sessionId、双层橙色卡片、常驻展开的 4 个命名输入框、冗长提示文），导致单屏放不下、底部操作按钮需滚动才能看到；需要在保留完整功能（两阶段模型整理、失败只重试、部分导出、仅原稿、自动/手工命名、一次导出目录）的前提下大幅精简结构，一屏呈现。

## 2. 变更目标

- **后端**：
  - `pkg/questionbank/store.go` 增加 `NextSegmentMeta`（`Name`/`Company`/`Issuer`/`Type`）预设能力，惰性新建下一分段时自动应用并清空预设，不产生 0 记录空分段污染。
  - `app/questionbank_next_exam.go` 新增 `StartNextExamWithMeta(confirmed bool, meta questionbank.NextSegmentMeta)`（完全兼容保留原 `StartNextExam(confirmed bool)`）；`QuestionBankStatus` 返回当前 `nextSegment` 预设摘要供前端回显。
- **前端**：
  - `NextExamConfirm.vue` 增加简洁可选的下一套命名表单（套题名称 + 可选单位/题型），留空也可直接开始，填写后在导出时自动复用并可修改。
  - `QuestionBankPanel.vue` 在顶部当前分段区回显「下一套已预设」名称提示。
  - `QuestionBankExportModal.vue` 极简化重构：顶部精简信息条、合并「模型整理开关 + 状态/建议/进度条/失败恢复」为单一紧凑卡片、突出「题库名称」并将「单位 / 出题方 / 题型」折叠为一键展开、底部取消/主操作按钮固定常驻不滚出视口。
