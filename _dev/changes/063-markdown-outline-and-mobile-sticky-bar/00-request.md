# 00-request — 导出 Markdown 折叠大纲、英文原文保真与同步端固定顶栏架构优化

## 变更编号与名称
- 编号：`063`
- 名称：`markdown-outline-and-mobile-sticky-bar`
- 分支：`dev/qsolver-custom`
- 创建时间：2026-12-04

## 需求背景
1. 导出的 Markdown 题库使用 6 级标题（`#` → `## 试题与解析` → `### 大类` → `#### 题型` → `##### 第 N 题` → `###### 参考答案与解析`），导致大纲冗余、层级深且不易折叠；且英文语言理解/选词填空/阅读理解题在整理时被译成生硬中文（如 `curb` 译成 `路沿石`），未保留英文原题。
2. 手机同步端（`pkg/mobile/web/index.html`）滚动长答案时顶部设置与状态栏会滚出视口，且快捷键默认全部折叠隐藏，无法常驻提醒核心解题快捷键；同时底部截图 Dock 硬编码中文标签字符串匹配。
3. 核验前期 Change 062 发现前端 Store 存在 `prepareExport`/`retryFailedExport` 重复逻辑与弹窗重复计数，以及后端 `prompt.txt` 覆盖绕过系统级契约的问题，需从架构上简洁重构。

## 目标与范围
1. **导出 Markdown 架构优化**：三套模板与离线渲染器 `validate_export.mjs` 统一改为 4 级语义标题树（`# 题库名` → `## 大类` → `### 题型` → `#### 第 N 题`）+ `<details><summary>参考答案与解析</summary>` 折叠答案块；在 `skill.go` 系统契约层加入通用原文语言保真规则（覆盖所有 `kind` 与 `prompt.txt` 覆盖）。
2. **手机同步端架构优化**：在 `mobile.ShortcutHint` 增加语义字段 `ID` 与 `Primary`（由 `app/mobile.go` 声明式下发、`Bridge.SetHints` 透传）；`index.html` 合并顶部栏与快捷键摘要为 `position: sticky; top: 0` 固定顶栏，默认折叠态下常驻显示核心解题快捷键胶囊，展开后显示全部快捷键。
3. **Change 062 架构清理**：`frontend/src/stores/questionbank.js` 收拢 `runOrganize` 单一命令并派生字数与超限状态，`QuestionBankExportModal.vue` 只做展示消费。

## 验收标准
- 导出 Markdown 大纲严格为 `#`→`##`→`###`→`####`，无 `## 试题与解析` 外壳与 `###### 参考答案与解析` 标题，答案与解析收入 `<details><summary>参考答案与解析</summary>`，三套模板与 `validate_export.mjs` 一致。
- 整理提示词（含 `prompt.txt` 覆盖）强制要求英文原题在 `stem`/`options` 保留英文原文，中文译文入 `translation`，中文解析入 `keyPoints`。
- 手机同步端顶栏固定（含主题切换、连接状态与核心解题快捷键），默认常驻显示核心解题快捷键，点击展开显示全部快捷键；前后端基于 `ID`/`Primary` 语义驱动并兼容无新字段的旧快照。
- 全量 Go 测试、23 项前端回归测试、Wails 候选包构建与独立 `codex_review` 全部通过。
