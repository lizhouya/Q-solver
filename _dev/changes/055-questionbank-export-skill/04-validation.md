# Change 055 — 验证记录

## 1. 自动验证结果

| 项目 | 结果 | 说明 |
|---|---|---|
| `go test ./... -count=1` | PASS | 全量 Go 包通过，含新增 `pkg/questionbank/skill_export_test.go`（内置 Skill 完整性、本地覆写与损坏回退、`visual_only`/`all`/`none` 三种配图策略、`auto`/`compact-review`/`english-speaking` 模板、多行代码与 Mermaid 图解及 XSS/外链中和） |
| `go test -race ./...` | BLOCKED | 既有 Windows 环境阻塞（启动阶段 `0xc0000139`），未宣称通过 |
| `go vet ./...` | PASS | 零告警 |
| `go build ./...` | PASS | 全量编译通过 |
| `go mod verify` | PASS | `all modules verified` |
| `frontend/*_test.mjs`（21 份） | PASS | 全部通过，含 `questionbank_history_regression_test.mjs` 新增的 Skill 模板/配图策略状态保持与请求透传测试 |
| `node pkg/mobile/web_dom_test.mjs` | PASS | Mobile DOM 回归通过 |
| `validate_export.mjs` 离线脚本自检 | PASS | 校验 JSON、输出「答案速查表」且仅对图形题嵌入 `assets/r1_2.png` |
| `npm --prefix frontend run build` | PASS | Vite 生产构建通过（3.17s） |
| `git diff --check` | PASS | 无空白/冲突标记异常 |
| 受保护文件漂移检查 | PASS | `PROTECTED_DRIFT_COUNT=0`（`go.mod`/`go.sum`/`wails.json`/`frontend/package*.json`/`frontend/wailsjs/**` 零改动） |

## 2. 候选构建产物（未晋升稳定版）

- 候选路径：`build/bin/testing/current/Q-Solver-candidate-change055.exe`
- 文件大小：`43,170,816` 字节（~41.17 MiB）
- SHA-256：`327972F11D352B7B9AB44AD03B33F773654DA4382AAE8BFAF2B409461B086BF9`
- 稳定版核验：`build/bin/Q-Solver.exe` 保持 Change 054 晋升版不变（SHA-256 `A03D07F2AEDF1C473EB5DFEC591CA84DF4F8B024DA2E32D15243255ABB79E5E2`），`build/bin/` 根目录仅此唯一稳定 EXE。

## 3. 人工实机验收项（2026-12-01 用户确认通过）

- [x] 启动合并候选版并确认导出弹窗「整理模板（Skill）」与「配图策略」配置与实际导出效果符合预期。
- [x] 随 Change 055–058 统一实机验收通过并晋升至稳定版 `build/bin/Q-Solver.exe`（大小 `43,213,312` 字节，SHA-256 `D85E3FF5F4E4200937BCBA5196B490C24C383A6EBEA5E68D81628C8CB5920D24`）；`go test -race ./...` 保持既有 Windows 环境 `BLOCKED` 披露。
