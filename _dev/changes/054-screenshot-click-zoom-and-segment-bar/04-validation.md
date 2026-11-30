# Change 054 — 验证记录

状态：自动验证全部通过 / race 环境阻塞 / GUI 实机验收待用户确认（NEEDS_USER）

## 一、自动验证清单

| 项目 | 命令 | 结果 | 说明 |
|---|---|---|---|
| 前端回归脚本 | `frontend/*_test.mjs`（共 21 项） | PASS | 全部通过 |
| 移动端 DOM 回归 | `node pkg/mobile/web_dom_test.mjs` | PASS | 全部通过 |
| 前端生产构建 | `npm --prefix frontend run build` | PASS | Vite 4.5.14 构建成功（2.63s） |
| Diff 格式检查 | `git diff --check` | PASS | 无错误 |
| Go 静态检查与编译 | `go vet ./...` & `go build ./...` | PASS | 0 告警、全部编译通过（本变更纯前端，后端单测已在 Change 053 全量通过） |
| Go 竞态检测 | `go test -race ./...` | BLOCKED | Windows 本机已知环境阻塞（`0xc0000139`） |
| Wails 候选构建 | `go run github.com/wailsapp/wails/v2/cmd/wails@v2.11.0 build -s -o Q-Solver-candidate-change054.exe -skipbindings -skipembedcreate -nosyncgomod -m -nocolour -v 1 -ldflags "-s -w" -tags prod` | PASS | 2.833s 编译完成 |
| 受保护文件漂移检查 | `git status --porcelain -- go.mod go.sum wails.json frontend/package.json frontend/package-lock.json frontend/wailsjs` | PASS | `PROTECTED_DRIFT_COUNT=0` |

## 二、构建产物核验

- **最新候选测试版（包含 Change 050–054，卡片右上角单垃圾桶直删确认）**：`build/bin/testing/current/Q-Solver-candidate-change054.exe`
  - 大小：`42,823,168` 字节（约 40.84 MB）
  - SHA-256（移动前后一致）：`A03D07F2AEDF1C473EB5DFEC591CA84DF4F8B024DA2E32D15243255ABB79E5E2`
  - Wails 依赖核验：`github.com/wailsapp/wails/v2 v2.11.0`
  - 清单文件：`build/bin/testing/current/SHA256SUMS` 已更新
- **旧候选归档**：`build/bin/archive/transient/Q-Solver-candidate-change054-r2.exe`、`Q-Solver-candidate-change054-r1.exe`、`Q-Solver-candidate-change053.exe`
- **根目录唯一稳定版（未改动）**：`build/bin/Q-Solver.exe`
  - SHA-256：`40CE66ACF8129B07AC1FBA60C395246B5AE0D3C881A576D0A6F2131C3C6299B7`

## 三、待用户实机验收项（NEEDS_USER）

1. 展开截图后确认已无多余「放大」与底部按钮，鼠标移入图片呈放大镜光标，左键点击图片直接打开全屏灯箱预览；点击顶部「隐藏截图（N）」收起。
2. 确认每轮答案底部仅保留「复制题号＋答案」「复制答案」「复制全文」与该轮实际模型名；顶部当前分段标题栏右侧展示「导出题库」「结束本段」「开始下一套」，无需滚动即可操作。
