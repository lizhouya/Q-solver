# 02-plan — 实施方案

## 1. 后端与模板（Codex 负责）
- **Markdown 模板与离线渲染器**：
  - `pkg/questionbank/skills/exam-bank-exporter/templates/{standard,compact-review,english-speaking}.md.tmpl` 及 `scripts/validate_export.mjs`：
    - 统一为 `# {{ .Name }}` → `## {{ .Name }}`（大类）→ `### {{ .Name }}`（题型）→ `#### 第 {{ .Number }} 题：{{ .Title }}`；无结构化题目时保留 `## 试题与解析` 空态提示；`compact-review` 保留 `## 答案速查表`；未整理项保留 `## 尚未结构化的提交`。
    - 题干、配图、选项保持直接可见；参考答案、译文、图解、知识点、解析要点、来源与核对说明放入模板原生 `<details>\n<summary>参考答案与解析</summary>\n\n...\n\n</details>`（注意空行确保内部 Markdown 列表、代码块与 Mermaid 正常渲染）。
- **系统级提示词契约（`pkg/questionbank/skill.go`）**：
  - 在 `defaultSkillOrganizePrompt` 与系统级组合层 `BuildOrganizePromptWithCustomInstruction`（同时覆盖 `prompt.txt` 场景）中明确**通用原文语言保真规则**：所有英文原题（含英语阅读理解、选词填空、完形填空、词汇语法、口语写作等，不限 `kind`）必须在 `stem` 与 `options` 中忠实保留截图英文原文、空格与选项顺序，严禁翻译为中文覆盖原题；中文翻译入 `translation`，中文解析入 `keyPoints`。
- **同步端快捷键语义契约（`pkg/mobile/state.go`、`pkg/mobile/bridge.go`、`app/mobile.go`）**：
  - `mobile.ShortcutHint` 新增 `ID string` (`json:"id,omitempty"`) 与 `Primary bool` (`json:"primary,omitempty"`)（`ID` 仅放稳定展示动作名，不含 VK/ComboID/路径/Token）。
  - `app/mobile.go` 的 `mobileShortcutHintDefinitions` 声明式标注稳定 `id` 及 `primary: true`（`screenshot`/`send`/`send_fast`/`cancel_solve`/`delete`）。
  - `Bridge.SetHints`、`hintsEqual`、`cloneHints` 完整透传并比较 `ID` 与 `Primary`。
- **Go 单测**：更新并补充 `pkg/questionbank/skill_export_test.go`、`pkg/mobile/bridge_server_test.go`、`app/mobile_test.go`。

## 2. 前端与同步端页面（Antigravity 负责）
- **手机同步端（`pkg/mobile/web/index.html`、`pkg/mobile/web_dom_test.mjs`）**：
  - 将 `<header>`（品牌/模型、`浅/深` 主题按钮、连接状态 badge、紧凑连接状态）与快捷键折叠栏整合入统一的 `position: sticky; top: 0; z-index: 90` 容器 `.top-dock`（支持 `safe-area` 与毛玻璃背景），并动态同步 `--top-dock-h` 到双栏 `.history-panel` 的 `top` / `max-height`。
  - `#shortcut-details` 保持默认折叠（无 `open` 属性），其 `<summary>` 内嵌 `#shortcut-primary-hints` 始终展示 `primary === true` 的核心解题快捷键胶囊（旧快照无 `primary` 时安全回退核心标签集）；展开后 `#shortcut-hints` 展示全部快捷键。
  - 底部 `#capture-status-card` 优先按 `hint.id` 匹配（兼容无 `id` 回退 `label`）。
- **Change 062 架构收拢（`frontend/src/stores/questionbank.js`、`frontend/src/components/QuestionBankExportModal.vue`、`frontend/questionbank_history_regression_test.mjs`）**：
  - 合并 `prepareExport` / `retryFailedExport` 为单一内部函数 `runOrganize`，由 store 统一导出 `exportCustomInstructionLength`、`exportCustomInstructionOverLimit`，弹窗直接消费 store 派生状态。

## 3. 风险与回滚
- 风险：旧单测断言 `## 试题与解析` / `###### 参考答案与解析` 或旧 `ShortcutHint` 结构体字面量相等；需同步更新对应断言并保持新字段 `omitempty` 向后兼容。
- 回滚：见 `05-rollback.md`，与 Change 059 文件完全隔离。
