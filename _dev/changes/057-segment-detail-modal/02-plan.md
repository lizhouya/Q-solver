# Change 057 — 实施方案

1. **改造 `frontend/src/components/QuestionBankPanel.vue`**：
   - 将分段详情移出 `.qb-body`，作为独立模态窗口 `.qb-detail-overlay`（`z-index: 2100`，高于题库主面板 `1100`、低于导出弹窗 `3200`）内的 `.qb-detail-dialog`（宽 `min(820px, 94vw)`，高 `max-height: 88vh`，实底 `var(--surface-popover)`，头部固定 + `.qb-detail-body` 独立滚动）。
   - 详情窗顶部集成该分段的「继续此分段」「导出…/重新导出…」「打开导出文件夹」与关闭按钮。
   - 已加载的提交截图支持点击直接弹出放大灯箱（`.qb-detail-lightbox`，`z-index: 2200`）。
   - `Esc` 键分层处理：优先关闭放大灯箱 → 其次关闭分段详情窗口（并将焦点还回题库面板，不关闭题库面板）→ 最后关闭题库面板。
   - 严格保持不使用 `v-html`，保留所有原有单条提交删除、元数据与整理结果展示。
2. **更新 `frontend/questionbank_history_regression_test.mjs`**：
   - 将旧的底部 `scrollIntoView` 静态断言更新为独立详情弹窗与灯箱预览契约断言。
3. **验证与候选版构建**：
   - 全量前端回归 + Vite + 全量 Go 门禁 + 构建 `build/bin/testing/current/Q-Solver-candidate-change057.exe`（包含 Change 055–057），旧 `change056.exe` 归档至 `archive/transient/`，不触碰稳定版 `build/bin/Q-Solver.exe`。
