# 验证记录 — 04

- `npm --prefix frontend run build`：PASS（3.43s）
- `frontend/*_test.mjs`（22 份）+ `pkg/mobile/web_dom_test.mjs`（共 23 份）：PASS
- `go build ./...`：PASS
- Wails 候选生产构建：PASS（`build/bin/testing/current/Q-Solver-candidate-change060.exe`，SHA-256 `C1344BD3C4240AC27E3DB00FB57D3B500F80C6D38362230B74904CBF05900226`，实际链接 `v2.11.0`，已清理 Wails v2.16 CLI runtime 噪音，根目录稳定版 `build/bin/Q-Solver.exe` 未动）
- Windows 实机 GUI 验收：`NEEDS_USER`（待确认 52 轮历史卡片完整展示与主界面行内编辑可输入保存）
