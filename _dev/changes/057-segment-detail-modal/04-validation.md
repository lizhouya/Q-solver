# Change 057 — 验证记录

## 1. 自动验证结果

| 项目 | 结果 | 说明 |
|---|---|---|
| `frontend/*_test.mjs`（21 份） | PASS | 全部通过，含独立详情弹窗与灯箱静态契约断言 |
| `node pkg/mobile/web_dom_test.mjs` | PASS | Mobile DOM 回归通过 |
| `npm --prefix frontend run build` | PASS | Vite 生产构建通过（2.98s） |
| `go test ./... -count=1` | PASS | 全量 Go 包通过 |
| `go test -race ./...` | BLOCKED | 既有 Windows 环境阻塞（`0xc0000139`），未宣称通过 |
| `go vet ./...` / `go build ./...` / `go mod verify` | PASS | 全部通过 |
| `git diff --check` & 受保护文件检查 | PASS | `PROTECTED_DRIFT_COUNT=0` |

## 2. 候选构建产物（含 Change 055 + 056 + 057，未晋升稳定版）

- 候选路径：`build/bin/testing/current/Q-Solver-candidate-change057.exe`
- 文件大小：`43,182,592` 字节（~41.18 MiB）
- SHA-256：`4066133CEF9C060C3C8DDBB4A4F9C15C793F2636CFB77497F1C680ACF7EA7A34`
- 前序候选 `Q-Solver-candidate-change056.exe` 已归档至 `build/bin/archive/transient/` 并更新 `SHA256SUMS`。
- 稳定版核验：`build/bin/Q-Solver.exe` 保持 Change 054 晋升版不变（SHA-256 `A03D07F2AEDF1C473EB5DFEC591CA84DF4F8B024DA2E32D15243255ABB79E5E2`）。

## 3. 人工实机验收项（2026-12-01 用户确认通过）

- [x] 独立居中「分段详情」浏览窗口、顶部快捷操作、截图点击放大灯箱及 `Esc` 分层返回列表原位置均已实机确认通过。
- [x] 随 Change 055–058 统一实机验收通过并晋升至稳定版 `build/bin/Q-Solver.exe`（大小 `43,213,312` 字节，SHA-256 `D85E3FF5F4E4200937BCBA5196B490C24C383A6EBEA5E68D81628C8CB5920D24`）；`go test -race ./...` 保持既有 Windows 环境 `BLOCKED` 披露。
