# 01-current-state — 动手前现状快照

## 仓库现状
- 分支：`dev/qsolver-custom`
- 工作区未提交资产：Change 059（RAG 知识库）与 Change 062（题库整理单次补充要求）。

## 相关代码现状
1. **Markdown 导出模板与离线校验器**：
   - `pkg/questionbank/skills/exam-bank-exporter/templates/{standard,compact-review,english-speaking}.md.tmpl` 与 `scripts/validate_export.mjs` 均输出 `## 试题与解析` → `### Category` → `#### Type` → `##### 第 N 题` → `###### 参考答案与解析`。
   - `pkg/questionbank/skill.go` 仅对 `english_speaking` 写了保留英文原文，`prompt.txt` 覆盖时直接替换整个系统提示词。
2. **手机同步端与后端快捷键契约**：
   - `pkg/mobile/state.go` 中 `ShortcutHint` 仅有 `Label`、`KeyName`；`app/mobile.go` 定义 17 项快捷键但未区分核心解题组；`Bridge.SetHints` 仅拷贝 `Label`/`KeyName`。
   - `pkg/mobile/web/index.html` 中 `<header>` 非固定定位；`#shortcut-details` 默认完全折叠无核心快捷键提醒；`renderCaptureStatus` 硬编码中文 `label` 字符串匹配。
3. **Change 062 前端代码**：
   - `frontend/src/stores/questionbank.js` 中 `prepareExport` 与 `retryFailedExport` 复制了提交/刷新/重加载逻辑；`QuestionBankExportModal.vue` 单独重复计算去空白码点长度。
