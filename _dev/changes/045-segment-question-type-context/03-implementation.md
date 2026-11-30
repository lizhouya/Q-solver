# 实现过程记录 03

## 实现日志

| 时间 | 步骤 | 改动内容 | 涉及文件 | 说明 / 决策原因 |
|---|---|---|---|---|
| 2026-11-28 22:53 | 事前归档 | 创建 Change 045 事前档案（00/01/02 及配套生命周期模板） | `_dev/changes/045-segment-question-type-context/*` | 遵循动码前先归档规则 |
| 2026-11-28 22:55 | 解析与持久化 | 新增 `QuestionTypeContext` 解析与安全格式化；扩展 `questionbank.Record.QuestionType` 与 `Store.CurrentQuestionTypeContext`；扩展 `solution.Request` 发送侧注入 | `pkg/answersummary/question_type.go`, `question_type_test.go`, `pkg/questionbank/types.go`, `store.go`, `continuation.go`, `question_type_test.go`, `pkg/solution/solution.go`, `solution_test.go` | 复刻 `NumberingContext` 分段派生模式，零额外模型调用、零依赖升级，天然兼容重试/重启/续接与 version 2 旧记录 |
| 2026-11-28 22:56 | App 串联与提示词 | `app/solve.go` 接入分段题型注入与无题库 epoch 内存兜底；在 Split/Discard/StartNextExam/Continue 全部边界清理兜底状态；`pkg/domain/prompts.go` 新增 `<SegmentQuestionTypeRules>` 与 `gen-speed` 适配 | `app/app.go`, `app/solve.go`, `app/questionbank.go`, `app/questionbank_continuation.go`, `app/questionbank_next_exam.go`, `app/solve_persistence_test.go`, `pkg/domain/prompts.go`, `pkg/domain/prompts_test.go` | 遵守统一锁顺序 `conversationMu -> questionBank.mu -> Store`，跨分段严格隔离 |
| 2026-11-28 22:56 | 桌面端题型徽章 | 在 `bilingual-markdown.js` 增加 `extractQuestionTypeFromMarkdown` / `extractActiveQuestionType`，在 `SolveView.vue` `.session-heading` 显示当前分段题型记忆徽章并补充回归测试 | `frontend/src/utils/bilingual-markdown.js`, `frontend/src/components/SolveView.vue`, `frontend/bilingual_layout_regression_test.mjs` | 纯前端实时派生，无需修改 Wails bindings |
| 2026-11-28 22:58 | 测试修正与全量复验 | 修正测试 PNG 辅助调用 `shot(t, false)` 及避免与系统提示示例词撞词的哨兵断言，复跑全量 Go 测试、`go vet`、`go build`、`go mod verify`、`git diff --check` | `pkg/questionbank/question_type_test.go`, `pkg/solution/solution_test.go`, `app/solve_persistence_test.go` | 全部自动门禁通过 |

## 与计划的偏差

- 无架构或范围偏差。未执行独立候选 `wails build`，未修改 `build/bin/Q-Solver.exe` 与 `releases/`。

## 关键决策纪要

1. **按 `Record` 顺序派生当前题型**：将本轮识别的新题型持久化在对应 `Record.QuestionType`，由 `Store.CurrentQuestionTypeContext(excludeRecordID)` 顺序扫描推导最新值。这同时解决了四类难题：重试不自污染、同分段新题型自然覆盖旧题型、切换/续接历史分段自动还原各分段自己的题型、重启程序不丢失当前分段记忆。
2. **独立于 `KeepContext`**：分段题型记忆通过轻量纯文本块（≤2 KiB）注入当前 `user` message 图片之前，不重发历史大图、不受 10 轮历史窗口裁剪限制，关闭 `KeepContext` 时同样持续生效。
3. **纯题型说明页不编造题目**：提示词明确允许仅包含题型说明/指导语的截图只输出两行题型确认块，不必输出 `## 最终答案汇总`，保持答案解析器与复制按钮行为干净无副作用。

## 遗留未完成项

- Windows GUI 实机交互与真实视觉模型分题型作答验收（`NEEDS_USER`）。
- 独立候选打包及按 Change 边界拆分授权提交待用户确认。
