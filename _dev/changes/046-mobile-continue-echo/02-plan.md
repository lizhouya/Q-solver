# 实施方案 — 02

## 1. 方案概述

在 `app/questionbank_continuation.go` 中将 `ContinueQuestionBankSession` 的持锁逻辑抽取为 `continueQuestionBankSessionLocked`，在释放 `conversationMu` 与 `questionBank.mu` 之后调用 `app/mobile.go` 新增的 `syncMobileContinuationDisplay(result.Detail)`：

1. 检查当前 `OutputMode` 与 Mobile 服务可用性（复用 `decideRoute`），仅 `needMobile == true` 且 `mobileBridge != nil` 时执行。
2. 先调用 `bridge.Reset()` 清理同步端旧分段展示。
3. 逆序查找目标分段 `detail.Records` 中最后一条 `Status == questionbank.Completed` 且 `strings.TrimSpace(Answer) != ""` 的记录；若存在，通过 `bridge.Publish("solution", record.Answer, answersummary.Result{Items: record.AnswerItems, CopyText: record.AnswerCopyText})` 推送到同步端，使在线同步端和随后刷新打开的同步端均能立即看到最新答案与卡片排版。

## 2. 改动清单

- `app/mobile.go`：新增 `syncMobileContinuationDisplay(detail QuestionBankSessionDetail)`。
- `app/questionbank_continuation.go`：拆出 `continueQuestionBankSessionLocked`，锁外调用 `syncMobileContinuationDisplay`。
- `app/questionbank_continuation_test.go`：新增双端回显、无已完成答案复位与桌面模式不推送 3 项单测。

## 3. 验证与回滚

- 聚焦运行 `go test ./app -run Continue -count=1`，随后全量 `go test ./... -count=1`、`go vet ./...`、`go build ./...`、`git diff --check`。
- 归档旧候选至 `archive/transient/` 后用固定 Wails v2.11.0 重新构建独立测试候选 `Q-Solver-candidate-change046.exe` 并校验保护文件与 `releases/` 零漂移。
- 回滚：定向还原上述 3 个文件即可，零持久化/协议副作用。
