# 06-notes — 总结与注意事项

## 关键设计取舍
- **零破坏向后兼容**：新增统一方法 `RunQuestionBankOrganize`，保留 `PrepareQuestionBankSegment` 与 `RetryFailedQuestionBankRecords` 原签名；无自定义要求时前端仍走原单参调用，既有 Wails 绑定与历史回归测试零破坏。
- **Unicode 码点一致口径**：前端不依赖原生 UTF-16 `maxlength`，统一按去除首尾空白后的 Unicode 码点计数并在提交前与 Go `utf8.RuneCountInString` 对齐，避免非 BMP 字符被静默截断。
- **严格临时单次语义**：补充要求仅保存在内存 ref 中，受理后/取消勾选/切换仅原稿/关闭弹窗/完成导出即清空，绝不落盘到偏好、分段元数据、导出请求或日志。

## 遗留项与后续状态
- 当前处于**未提交 / 待用户实机 GUI 验收**状态，尚未 Close，未执行任何 `git commit` / `git push` / 稳定版晋升。
- 与工作区中未提交的 Change 059（RAG 知识库）完全文件隔离，后续可按用户授权分别提交。
