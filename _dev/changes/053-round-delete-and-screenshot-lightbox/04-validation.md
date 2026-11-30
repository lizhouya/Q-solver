# Change 053 — 验证记录

状态：自动验证全部通过 / race 环境阻塞 / GUI 实机验收待用户确认（NEEDS_USER）

## 一、自动验证清单

| 项目 | 命令 | 结果 | 说明 |
|---|---|---|---|
| Go 全量单测 | `go test ./... -count=1` | PASS | 全部 14 个含测试包通过（含 `TestDeleteRecordRemovesSingleRoundAndScreenshots` 与 `TestDeleteQuestionBankRecordApp`） |
| Go 静态检查 | `go vet ./...` | PASS | 0 告警 |
| Go 编译 | `go build ./...` | PASS | 全部包编译通过 |
| Go 模块校验 | `go mod verify` | PASS | `all modules verified` |
| Go 竞态检测 | `go test -race ./...` | BLOCKED | Windows 本机已知环境阻塞（`0xc0000139`） |
| 前端回归脚本 | `frontend/*_test.mjs`（共 21 项） | PASS | 全部通过（含扩展后的 `history_round_selection`、`round_screenshots`、`questionbank_history`） |
| 移动端 DOM 回归 | `node pkg/mobile/web_dom_test.mjs` | PASS | 全部通过 |
| 前端生产构建 | `npm --prefix frontend run build` | PASS | Vite 4.5.14 构建成功（3.43s） |
| Diff 格式检查 | `git diff --check` | PASS | 无错误 |
| Wails 候选构建 | `go run github.com/wailsapp/wails/v2/cmd/wails@v2.11.0 build -s -o Q-Solver-candidate-change053.exe -skipbindings -skipembedcreate -nosyncgomod -m -nocolour -v 1 -ldflags "-s -w" -tags prod` | PASS | 3.056s 编译完成 |
| 受保护文件漂移检查 | `git status --porcelain -- go.mod go.sum wails.json frontend/package.json frontend/package-lock.json frontend/wailsjs` | PASS | `PROTECTED_DRIFT_COUNT=0` |

## 二、构建产物核验

- **最新候选测试版（包含 Change 050 + 051 + 052 + 053，仅保留清晰三点入口 + 右键菜单）**：`build/bin/testing/current/Q-Solver-candidate-change053.exe`
  - 大小：`42,824,704` 字节（约 40.84 MB）
  - SHA-256（移动前后一致）：`BF55B18E0D7CFA9311AABECB8E8930CB09AD1EF66BCAC3F9D9FD4FF7A7862710`
  - Wails 依赖核验：`github.com/wailsapp/wails/v2 v2.11.0`
  - 清单文件：`build/bin/testing/current/SHA256SUMS` 已更新
- **旧候选归档**：`build/bin/archive/transient/Q-Solver-candidate-change053-r2.exe`、`Q-Solver-candidate-change053-r1.exe`、`Q-Solver-candidate-change052.exe`
- **根目录唯一稳定版（未改动）**：`build/bin/Q-Solver.exe`
  - SHA-256：`40CE66ACF8129B07AC1FBA60C395246B5AE0D3C881A576D0A6F2131C3C6299B7`

## 三、待用户实机验收项（NEEDS_USER）

1. 在左侧「历史记录」第 1 轮卡片点击右上角 `⋮` →「删除此轮记录」→ 行内「删除」，核对仅移除该测试轮次、剩余第 2/3 轮保留且题库计数同步变为 2 次提交（导出时也不再包含被删测试题）。
2. 在「笔试题库」分段详情中测试「删除此提交」行内二次确认。
3. 在解题区截图栏点击「显示截图」确认同排卡片不再拉高留白，点击「放大」或「点击放大查看清晰原图」核对全屏灯箱的缩放（按钮/滚轮）、多图左右切换及 Esc 关闭体验。
