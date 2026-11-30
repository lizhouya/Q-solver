# Change 052 — 验证记录

状态：自动验证全部通过 / race 环境阻塞 / GUI 实机验收待用户确认（NEEDS_USER）

## 一、自动验证清单

| 项目 | 命令 | 结果 | 说明 |
|---|---|---|---|
| Go 全量单测 | `go test ./... -count=1` | PASS | 全部 14 个含测试包通过（含 `TestNextSegmentMetaAppliedLazilyAndClearedOnce` 与 `TestStartNextExamWithMetaReusedInExportDraft`） |
| Go 静态检查 | `go vet ./...` | PASS | 0 告警 |
| Go 编译 | `go build ./...` | PASS | 全部包编译通过 |
| Go 模块校验 | `go mod verify` | PASS | `all modules verified` |
| Go 竞态检测 | `go test -race ./...` | BLOCKED | Windows 本机已知环境阻塞（`0xc0000139`） |
| 前端回归脚本 | `frontend/*_test.mjs`（共 21 项） | PASS | 全部通过 |
| 移动端 DOM 回归 | `node pkg/mobile/web_dom_test.mjs` | PASS | 全部通过 |
| 前端生产构建 | `npm --prefix frontend run build` | PASS | Vite 4.5.14 构建成功（7.83s） |
| Diff 格式检查 | `git diff --check` | PASS | 无错误 |
| Wails 候选构建 | `go run github.com/wailsapp/wails/v2/cmd/wails@v2.11.0 build -s -o Q-Solver-candidate-change052.exe -skipbindings -skipembedcreate -nosyncgomod -m -nocolour -v 1 -ldflags "-s -w" -tags prod` | PASS | 3.058s 编译完成 |
| 受保护文件漂移检查 | `git status --porcelain -- go.mod go.sum wails.json frontend/package.json frontend/package-lock.json frontend/wailsjs` | PASS | `PROTECTED_DRIFT_COUNT=0` |

## 二、构建产物核验

- **最新候选测试版（包含 Change 050 + 051 + 052）**：`build/bin/testing/current/Q-Solver-candidate-change052.exe`
  - 大小：`42,801,152` 字节（约 40.82 MB）
  - SHA-256（移动前后一致）：`55966A89C9C6E771D55E66B50CE15EE92501A6313F3C42F1B804F8F37D39D33B`
  - Wails 依赖核验：`github.com/wailsapp/wails/v2 v2.11.0`
  - 清单文件：`build/bin/testing/current/SHA256SUMS` 已更新
- **旧候选归档**：`build/bin/archive/transient/Q-Solver-candidate-change051.exe`（SHA-256 `DD6D3D3AF6B413AECF8211C4E1A9A9F1F6D64AB4995E7BA30A58DD2F2246D8E6`）
- **根目录唯一稳定版（未改动）**：`build/bin/Q-Solver.exe`
  - SHA-256：`40CE66ACF8129B07AC1FBA60C395246B5AE0D3C881A576D0A6F2131C3C6299B7`

## 三、待用户实机验收项（NEEDS_USER）

1. 点击「开始下一套」，在弹窗中填写下一套名称（如 `字节后端笔试`）及可选单位/题型后确认，核对题库面板显示「下一套已预设」，下一次截图解题后自动建段并带入该命名。
2. 点击「导出本段…」，核对新「导出题库」弹窗一屏简洁呈现、自动复用当前套题名称且随时可修改、次要字段可一键展开、底部按钮常驻可见。
