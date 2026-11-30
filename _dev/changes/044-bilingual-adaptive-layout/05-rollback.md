# 回滚预案 05

## 回滚策略

- [x] **B. 定向还原**：恢复 `pkg/domain/prompts.go`、`pkg/domain/prompts_test.go`、`frontend/src/utils/markdown-latex.js`、`frontend/src/styles/global.css`、`frontend/src/components/SolveView.vue`、`pkg/mobile/web/index.html`、`pkg/mobile/web_dom_test.mjs` 到变更前状态，并删除新增的 `frontend/src/utils/bilingual-markdown.js` 与 `frontend/bilingual_layout_regression_test.mjs`。
- [ ] **D. Git 级回滚**：若未来已授权提交，经用户明确授权后对功能提交与治理提交执行 `git revert`（禁止非授权 `git reset --hard`）。

## 回滚触发条件

1. 英文题回答破坏 `## 最终答案汇总` 表格解析或导致复制按钮大面积失效。
2. 桌面端或同步端双语渲染导致代码块/公式/普通中文题目排版错乱或 XSS 风险。
3. 任意自动化测试或前端/Go 构建回归失败且无法及时修复。

## 实际回滚记录（如发生）

| 时间 | 触发原因 | 采用策略 | 结果 | 后续行动 |
|---|---|---|---|---|
| （未发生） | - | - | - | - |
