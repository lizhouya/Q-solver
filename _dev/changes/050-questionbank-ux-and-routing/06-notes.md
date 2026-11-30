# Change 050 — 总结与注意事项

状态：候选版待实机验收（未提交、未推送、未晋升稳定版、未 Close）

## 关键设计与踩坑记录

1. **并发整理取消与致命错误防死锁**：在 `pkg/questionbank/organize.go` 中引入派生 `workCtx, cancelWork := context.WithCancel(ctx)`，确保任一 worker 遇到落盘致命错误时立即解除生产者阻塞并停止兄弟 worker；进度通知在 `progressMu` 锁内发出以保证进度单调不回退。
2. **多模型路由与模型覆盖**：`llm.NewRoutedProvider` 返回 `*llm.RouterProvider` 时，通过 `organizeModelForProvider` 传空模型名，避免主模型名称覆盖备用通道自己的模型 ID；单路模式仍回退使用 `cfg.Model`。
3. **测试目录隔离**：`app/questionbank_manage_test.go` 使用 `t.Setenv("APPDATA"/"XDG_CONFIG_HOME"/"HOME", t.TempDir())` 严格隔离测试配置，避免触碰本机用户配置文件。
4. **删除安全边界**：`DeleteArchivedSession` 在前后端双重限制仅允许删除非当前活动/待恢复的历史归档分段（`Ended` / `Exported` / `Discarded`），并通过行内二次确认替代 `window.confirm()`；物理清空当前分段仍走原有 `DiscardCurrent`（Change 034）路径。

## 当前授权与工作区状态

- 当前分支：`dev/qsolver-custom`（`main` 未改动，`upstream` 未触碰）。
- 工作区状态：**仅有 Change 050 预期未提交修改**（未调用 `git add`/`commit`/`push`，未晋升 `build/bin/Q-Solver.exe`）。
- 待用户实机测试 `build/bin/testing/current/Q-Solver-candidate-change050.exe` 并明确授权后，再决定是否晋升稳定版及执行双提交/推送。
