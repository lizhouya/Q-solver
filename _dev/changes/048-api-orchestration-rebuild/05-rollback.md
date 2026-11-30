# Change 048 — 回滚预案

- 未获提交授权前不执行 Git 提交；可按工作树文件清单回退或使用 `build/bin/Q-Solver.exe` 稳定版 / `build/bin/archive/transient/Q-Solver-candidate-change047.exe` 回滚。
- 所有新增配置字段均带 `omitempty` 与安全默认值，兼容历史配置文件读取。
