# 变更请求 — 00

| 字段 | 值 |
|---|---|
| 变更编号 | `046-mobile-continue-echo` |
| 提出人 | 用户 |
| 提出日期 | 2026-11-29 |
| 关联 Change | 在工作区中与未提交的 Change 044 / 045 叠加构建；代码与测试边界独立 |
| 状态 | `进行中 / 自动验证全通过 / 候选 EXE 已构建 / GUI 与同步端实测 NEEDS_USER / 未提交未发布` |

## 1. 背景与问题

当用户重启应用或在题库面板点击“继续此分段（ContinueQuestionBankSession）”恢复历史分段时，桌面主界面会恢复该分段的历史轮次和答案，但同步显示端（Mobile Output）仍维持空白待命或停留在旧分段画面，直到下一题解题完成才刷新。

## 2. 目标

1. 点击“继续此分段”成功切换到目标分段后，在 `OutputMode` 为 `dual` 或 `mobile`（且 Mobile 服务可用）时，自动重置同步端旧分段展示，并立即回显目标分段中**最新一条已完成记录**的答案及结构化可复制答案项。
2. 若目标分段没有已完成的有效答案，同步端重置为干净待命态，不残留上一个分段的旧答案。
3. 当 `OutputMode` 为 `desktop` 或 Mobile 服务未启动时，不推送任何内容、不影响续接流程。
4. 保持锁顺序安全：同步端回显在释放 `conversationMu` 与 `questionBank.mu` 之后执行，不修改 Wails bindings、Mobile SSE 协议或题库持久化格式。

## 3. 验收标准

- [x] `ContinueQuestionBankSession` 成功后，在 `dual`/`mobile` 模式下，同步端先清旧分段再回显目标分段最新已完成答案（含 `Answer`、`AnswerItems`、`AnswerCopyText`）。
- [x] 目标分段无已完成答案时，同步端回到 `idle` 待命态，不残留旧分段答案。
- [x] `desktop` 模式或无 Mobile 服务时，`ContinueQuestionBankSession` 不触发同步端推送且行为不变。
- [x] 新增单元测试验证上述 3 种场景，全量 `go test ./...`、`go vet ./...`、`go build ./...` 与 `git diff --check` 通过。
- [x] 构建并校验最新独立测试候选 EXE（固定 Wails v2.11.0，不覆盖稳定版 `build/bin/Q-Solver.exe` 与 `releases/`）。
- [ ] Windows GUI + 同步端实机验证“重启后继续分段自动回显卡片排版”（`NEEDS_USER`）。

## 4. 非目标 / 明确不做

- 不修改 `pkg/mobile/bridge.go` 或 SSE 协议。
- 不修改浏览器本地存储策略（同步端仍零 `localStorage`/`sessionStorage`）。
- 不修改应用冷启动（未点击“继续此分段”）的默认待命行为。
- 不自动提交/推送/发布，不覆盖根目录稳定版 EXE。

## 5. 影响面预估

- 业务源码：`app/mobile.go`、`app/questionbank_continuation.go`
- 测试：`app/questionbank_continuation_test.go`
- 治理：`_dev/changes/046-mobile-continue-echo/00~06`、`_dev/changes/INDEX.md`
