# 03-implementation — 实现过程记录

## 执行分工（Track C · balanced）
1. **双方案对撞与前期架构审计**：Codex `gpt-6.2-sol / medium`（`thread_id: 01a24135-8c24-7633-b4f0-de02d7195ce8`）与本地对撞，识别并规划了 Change 062 补丁重构与 Change 063 两项架构升级，获用户确认后启动实施。
2. **后端与模板实现（Codex `gpt-6.2-sol / low`，`thread_id: 01a24139-e3cb-7700-964f-5e2a60739fe0`）**：
   - `pkg/questionbank/skills/exam-bank-exporter/templates/{standard,compact-review,english-speaking}.md.tmpl` 与 `scripts/validate_export.mjs`：统一重构为 4 级语义大纲（`# 题库名` → `## 大类` → `### 题型` → `#### 第 N 题`）+ `<details><summary>参考答案与解析</summary>` 折叠答案区。
   - `pkg/questionbank/skill.go`：新增 `sourceLanguageFidelityRule`，并在 `defaultSkillOrganizePrompt` 与 `BuildOrganizePromptWithCustomInstruction`（同时覆盖 `prompt.txt`）统一强制英文原题保真。
   - `pkg/mobile/state.go`、`pkg/mobile/bridge.go`、`app/mobile.go`：`ShortcutHint` 新增语义字段 `ID` 与 `Primary`，声明式标注 5 个核心解题快捷键，`Bridge.SetHints` 与 `hintsEqual` 完整透传。
   - 同步更新 `pkg/questionbank/skill_export_test.go`、`pkg/questionbank/segment_test.go`、`pkg/mobile/bridge_server_test.go`、`app/mobile_test.go`、`app/routing_test.go`。
3. **前端与同步端页面实现（本地）**：
   - `pkg/mobile/web/index.html`、`pkg/mobile/web_dom_test.mjs`：合并顶部控制区与快捷键栏为 `position: sticky; top: 0` 固定 `.top-dock`（含 `safe-area` 与 `--top-dock-h` 侧栏偏移同步）；默认折叠态常驻显示 `#shortcut-primary-hints` 核心解题快捷键胶囊，展开显示全部；底部截图 Dock 优先按 `hint.id` 匹配并保留旧快照回退。
   - `frontend/src/stores/questionbank.js`、`frontend/src/components/QuestionBankExportModal.vue`、`frontend/questionbank_history_regression_test.mjs`：收拢 `runOrganize` 单一命令并导出 `exportCustomInstructionLength` / `exportCustomInstructionOverLimit`，弹窗直接消费 store 派生状态。
4. **独立评审与加固**：
   - Round 1/2（`gpt-6.2-sol / medium`，`thread_id: 01a24141-13c2-79a1-8e06-eea98ec68f18`）：将 `compact-review` 的 `## 答案速查表` 同样收入 `<details>` 折叠块、将 `compact-review` 译文改为独立段落、将非编程题块级答案转入 `AnswerBlock`、让 `readValidatedCustomInstruction` 直接复用 `exportCustomInstructionOverLimit`，并完善 Change 062 共享文件回滚说明。
   - Round 2/2（`gpt-6.2-sol / low`，`thread_id: 01a2414a-3f6a-7880-9481-383d71410efa`）：新增 `closeUnbalancedFences` 自动补齐未闭合代码围栏、补齐单行有序列表（`1. ` / `1) `）块级判断（Go + Node 同步），并把 Change 059 RAG 中发现的「移除来源后旧索引未过滤」问题记录至后续 RAG 专项优化清单。
