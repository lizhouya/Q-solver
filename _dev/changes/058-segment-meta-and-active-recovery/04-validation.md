# Change 058 — 验证记录

## 1. 自动验证结果

| 项目 | 结果 | 说明 |
|---|---|---|
| `frontend/*_test.mjs`（21 份） | PASS | 全部通过，含元信息编辑、空分段主界面分段栏与 `active` 分段恢复契约 |
| `node pkg/mobile/web_dom_test.mjs` | PASS | Mobile DOM 回归通过 |
| `npm --prefix frontend run build` | PASS | Vite 生产构建通过（2.64s） |
| `go test ./... -count=1` | PASS | 全量 Go 包通过（含 `pkg/questionbank`、`app` 新增用例） |
| `go test -race ./...` | BLOCKED | 既有 Windows 环境阻塞（`0xc0000139`），未宣称通过 |
| `go vet ./...` / `go build ./...` / `go mod verify` | PASS | 全部通过 |
| `git diff --check` & 受保护文件检查 | PASS | 已清除 Wails CLI v2.16 对 `frontend/wailsjs/runtime/*` 的生成噪音并复核 `PROTECTED_DRIFT_COUNT=0` |

## 2. 稳定版晋升与产物归档（含 Change 055–058）

- 最终稳定版：`build/bin/Q-Solver.exe`（根目录唯一 EXE）
- 文件大小：`43,213,312` 字节（~41.21 MiB）
- SHA-256：`D85E3FF5F4E4200937BCBA5196B490C24C383A6EBEA5E68D81628C8CB5920D24`
- 链接 Wails 版本：`github.com/wailsapp/wails/v2 v2.11.0`（`go version -m` 核验）
- 验证版归档：`build/bin/archive/validation/change-058/Q-Solver-candidate-change058.exe`（含 `SHA256SUMS`）
- 旧稳定版归档：`build/bin/archive/superseded/change-058/Q-Solver-before-change058.exe`（原 Change 054 稳定版，SHA-256 `A03D07F2AEDF1C473EB5DFEC591CA84DF4F8B024DA2E32D15243255ABB79E5E2`，含 `SHA256SUMS`）
- 前序临时候选：`Q-Solver-candidate-change055.exe` / `056.exe` / `057.exe` 均已归档至 `build/bin/archive/transient/` 并更新 `SHA256SUMS`；`build/bin/testing/current/` 已清空；`build/bin/releases/` 哈希不变。

## 3. 人工实机验收项（2026-12-01 用户确认通过）

- [x] 启动 `Q-Solver-candidate-change058.exe`，首次进入确认保持主窗口欢迎界面（`WelcomeView`）。
- [x] 打开题库面板，确认历史残留为 `记录中` 的「华为销服_英语」自动归位为 `待恢复` 并支持「继续此分段」「导出…」「编辑信息」；导出后的分段亦支持继续。
- [x] 在题库面板及主界面分段栏通过「编辑信息」修改名称、招聘单位、出题方与题目类型，落盘及复用正常。
- [x] 选择空分段或有记录分段进入主界面，顶部分段信息栏完整展示分段名称与笔试题元信息。
