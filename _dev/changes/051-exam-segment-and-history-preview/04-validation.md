# Change 051 — 验证记录

状态：自动验证全部通过 / race 环境阻塞 / GUI 实机验收待用户确认（NEEDS_USER）

## 一、自动验证清单

| 项目 | 命令 | 结果 | 说明 |
|---|---|---|---|
| Go 全量单测 | `go test ./... -count=1` | PASS | 全部 14 个含测试包通过（含 `TestNormalizedExportNamePrefersSessionName`） |
| Go 静态检查 | `go vet ./...` | PASS | 0 告警 |
| Go 编译 | `go build ./...` | PASS | 全部包编译通过 |
| Go 模块校验 | `go mod verify` | PASS | `all modules verified` |
| Go 竞态检测 | `go test -race ./...` | BLOCKED | Windows 本机已知环境阻塞（`0xc0000139`） |
| 前端回归脚本 | `frontend/*_test.mjs`（共 21 项） | PASS | 全部通过（含扩展后的 `history_round_selection_regression_test.mjs` 与 `questionbank_history_regression_test.mjs`） |
| 移动端 DOM 回归 | `node pkg/mobile/web_dom_test.mjs` | PASS | 全部通过 |
| 前端生产构建 | `npm --prefix frontend run build` | PASS | Vite 4.5.14 构建成功（5.19s） |
| Diff 格式检查 | `git diff --check` | PASS | 无错误 |
| Wails 候选构建 | `go run github.com/wailsapp/wails/v2/cmd/wails@v2.11.0 build -s -o Q-Solver-candidate-change051.exe -skipbindings -skipembedcreate -nosyncgomod -m -nocolour -v 1 -ldflags "-s -w" -tags prod` | PASS | 3.347s 编译完成 |
| 受保护文件漂移检查 | `git status --porcelain -- go.mod go.sum wails.json frontend/package.json frontend/package-lock.json frontend/wailsjs` | PASS | `PROTECTED_DRIFT_COUNT=0` |

## 二、构建产物核验（遵循 `_dev/build-artifact-policy.md`）

- **最新候选测试版（包含 Change 050 + Change 051）**：`build/bin/testing/current/Q-Solver-candidate-change051.exe`
  - 大小：`42,785,280` 字节（约 40.80 MB）
  - SHA-256（移动前后一致）：`DD6D3D3AF6B413AECF8211C4E1A9A9F1F6D64AB4995E7BA30A58DD2F2246D8E6`
  - Wails 依赖核验：`github.com/wailsapp/wails/v2 v2.11.0`
  - 清单文件：`build/bin/testing/current/SHA256SUMS` 已更新
- **旧候选归档**：`build/bin/archive/transient/Q-Solver-candidate-change050.exe`（SHA-256 `7CC39B78A985B2479AE2497E70DBD87A90B3796625C2691AB2225B2BFE51D037`）
- **根目录唯一稳定版（未改动）**：`build/bin/Q-Solver.exe`
  - SHA-256：`40CE66ACF8129B07AC1FBA60C395246B5AE0D3C881A576D0A6F2131C3C6299B7`

## 三、待用户实机验收项（NEEDS_USER）

1. 打开左侧「历史记录」栏，核对多轮卡片（含 `# 逐题解析`、`### 题目`、`> **当前分段题型**` 等不同格式回复）预览文字字号、粗细与 2 行截断是否完全统一，且不再压住底部时间或露出 `**`/`>` 符号。
2. 打开「笔试题库」分段管理面板：
   - 测试顶部当前套题显示真实名称与「重命名」快捷编辑（重命名后同步主解题区标题）。
   - 测试在面板内直接点击「开始下一套」，确认弹窗浮在顶层、确认后封存当前套题并实时刷新下方「最近 20 个分段」列表。
   - 测试「导出本段…」整理提取题目和答案生成完整 Markdown 题库文件（`<套题名>.md` + `原始记录.md`），确认整理进度条/取消整理按钮和导出后「打开文件夹」正常。
