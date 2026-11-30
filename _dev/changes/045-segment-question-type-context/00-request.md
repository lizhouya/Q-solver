# 变更请求 — 00

| 字段 | 值 |
|---|---|
| 变更编号 | `045-segment-question-type-context` |
| 提出人 | 用户 |
| 提出日期 | 2026-11-28 |
| 关联 Change | 在工作区中与未提交的 Change 044 叠加验证；代码边界与提交边界保持独立，复用 Change 022 的分段 `NumberingContext` 发送侧注入模式 |
| 状态 | `进行中 / 自动验证全通过 / GUI 与真实模型 NEEDS_USER / 未提交未发布` |

## 1. 背景与问题

在在线笔试/测评中，整场考试往往按题型模块（如英语口语、不定项选择、行测资料分析、指定语言编程题、性格测评等）分段推进。用户通常会在某一大题/分段开始前截取“题型说明页 / 指导语页”或第一道带题型要求的题目。

当前存在以下痛点：

1. `KeepContext` 默认关闭，且即便开启也会随历史重复发送大图并在 10 轮后被裁剪；一旦用户截完题型说明页后再截后续具体题目，后续页面不再重复题型规则，模型无法持续按该题型方向答题。
2. 纯题型说明页没有具体待解题目时，提示词未明确允许“确认记住题型而不臆造题目/不强行输出汇总表”。
3. 缺少按题库分段（Session）隔离的轻量化“题型记忆”机制：同一分段需要让首个题型截图持续影响后续轮次，直到同一分段内出现下一个新题型截图自动覆盖；不同分段（结束本段、清空本段、开始下一套笔试、继续历史分段）必须彼此完全隔离。

## 2. 目标

1. **分段级题型记忆（不依赖 KeepContext、零额外模型调用）**：在每次解题完成后自动提取回答开头结构化的“当前分段题型 + 作答要求”，随当前题库分段 `Record` 持久化；同一分段后续请求自动以轻量纯文本注入当前 `user` message（图片之前、不进入 system），持续指导答题方向。
2. **新题型自动覆盖**：同一分段内若出现新的题型说明或明显题型切换，模型输出更新后的题型块，后端自动覆盖生效，后续题目即切换至新题型方向。
3. **跨分段严格隔离与续接恢复**：
   - “结束本段（Split）”、“清空本段（Discard/Delete）”、“开始下一套笔试（StartNextExam）”后开启的新分段题型记忆自动归零，不受旧分段影响。
   - “继续此分段（ContinueQuestionBankSession）”切换回历史分段时，自动恢复该历史分段自身的最近有效题型，不与原分段串扰。
   - 重试第 $k$ 轮时，仅读取第 $0 \dots k-1$ 轮的已完成题型记录，避免失败轮/当前轮自我污染。
   - 未配置题库目录时，提供按 `conversationEpoch` 隔离的内存兜底题型记忆。
4. **纯说明页友好 & UI 可见**：纯题型说明截图可仅确认记住题型而不编造假题；桌面主界面会话栏实时显示当前分段已激活的题型徽章（无需修改 Wails bindings）。

## 3. 验收标准

- [x] `pkg/answersummary/question_type.go` 能确定性解析 `> **当前分段题型**：...` 与 `> **作答要求**：...`（跳过代码块与汇总表后内容、过滤无效占位值与控制字符并限长），并能安全格式化为 `【当前分段题型上下文】`。
- [x] `pkg/questionbank` 在 `Record` 中兼容存储 `QuestionType`（`omitempty`，保持 schema version 2），提供 `CurrentQuestionTypeContext(excludeRecordID)`：同分段持续继承、新题型覆盖、重试排除当前轮、封段/清空后新分段归零、续接历史分段恢复各自题型。
- [x] `pkg/solution/solution.go` 将非空 `QuestionTypeContext` 作为纯文本 part 注入当前 `user` message 图片之前（不进入 system），零值时与原有请求完全一致。
- [x] `app/` 正确在有题库时从 `Store.CurrentQuestionTypeContext` 注入，在无题库时用按 `conversationEpoch` 隔离的内存兜底，且所有分段边界操作（Split/Discard/StartNextExam/Continue）均清理/切换隔离。
- [x] `pkg/domain/prompts.go` 增加 `<SegmentQuestionTypeRules>` 与 `gen-speed` 适配规则，明确纯题型说明页不编造题目、不强行输出汇总表，明确同题型沿用、新题型覆盖与禁止放于汇总表之后。
- [x] 桌面端 `SolveView.vue` 基于当前分段已完成轮次实时展示“当前题型”徽章及作答要求提示，不修改 `frontend/wailsjs`。
- [x] 新增单元测试与集成测试覆盖解析/格式化、Store 分段隔离与覆盖、Solver 注入、App 端到端全流程（题型说明→后续题继承→新题型覆盖→封段/下一套/续接隔离）及前端提取函数；全量 Go 与前端回归验证通过。
- [ ] Windows GUI 与真实视觉模型实机验证（`NEEDS_USER`）。

## 4. 非目标 / 明确不做

- 不新增第二次模型调用，不引入新依赖，不修改 `go.mod` / `go.sum` / `frontend/package.json`。
- 不修改 Wails 公开方法签名或重新生成 `frontend/wailsjs/**`。
- 不修改 `pkg/answersummary` 的 `## 最终答案汇总` 三列表格 schema 与复制协议。
- 不改变 `KeepContext` 开关语义与历史图片发送上限逻辑。
- 不自动 commit / push / release，不覆盖 `build/bin/Q-Solver.exe`。

## 5. 影响面预估

- 业务源码：
  - `pkg/answersummary/question_type.go`（新增）
  - `pkg/questionbank/types.go`、`pkg/questionbank/store.go`、`pkg/questionbank/continuation.go`
  - `pkg/solution/solution.go`
  - `pkg/domain/prompts.go`
  - `app/app.go`、`app/solve.go`、`app/questionbank.go`、`app/questionbank_continuation.go`、`app/questionbank_next_exam.go`
  - `frontend/src/utils/bilingual-markdown.js`、`frontend/src/components/SolveView.vue`
- 测试文件：
  - `pkg/answersummary/question_type_test.go`（新增）
  - `pkg/questionbank/continuation_test.go`（或新增 `pkg/questionbank/question_type_test.go`）
  - `pkg/solution/solution_test.go`
  - `pkg/domain/prompts_test.go`
  - `app/solve_persistence_test.go`
  - `frontend/bilingual_layout_regression_test.mjs`
- 治理文档：
  - `_dev/changes/045-segment-question-type-context/00~06` 与 `_dev/changes/INDEX.md`

## 6. 附带约束

- 遵循 `AGENTS.md > CLAUDE.md > Change 045`。
- 严格遵守锁顺序 `conversationMu -> questionBank.mu -> Store -> Solver`。
- 不触碰 `main`、`upstream`、用户个人配置或密钥。
