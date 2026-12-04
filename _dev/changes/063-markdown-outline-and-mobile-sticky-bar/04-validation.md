# 04-validation — 验证记录

## 自动化验证（最终修复后全量重跑通过）
- `npm --prefix frontend run build`：**PASS**（`✓ built in 2.94s`）
- `go test ./... -count=1`：**PASS**（全部 23 个 Go 包通过）
- `go vet ./...`：**PASS**
- `go build ./...`：**PASS**
- `go mod verify`：**PASS**（`all modules verified`，`go.mod`/`go.sum` 无改动）
- 全量前端与同步端回归测试（22 个 `frontend/*_test.mjs` + `pkg/mobile/web_dom_test.mjs`）：**PASS**（`23/23` 通过）
- `git diff --check`：**PASS**
- `go test -race ./...`：**BLOCKED**（Windows 宿主既有 `-race` 运行时 `0xc0000139` 阻塞，未宣称通过）

## 候选构建产物
- 路径：`build/bin/testing/current/Q-Solver-candidate-change063-r4.exe`（宽屏单行融合顶栏：左品牌区与历史栏同宽 `clamp(200px,22vw,240px)` 对齐、中段常驻大字号 `13px` 核心快捷键条、右主题/状态，展开浮层下拉不挤占解题区）
- 大小：`43,617,792` bytes
- SHA-256：`CA708B851482644C22CB70600851654C12C1D06167314E84FF9E869B697F0B28`
- Wails 依赖核验：`github.com/wailsapp/wails/v2 v2.11.0`
- 稳定版 `build/bin/Q-Solver.exe`：未覆盖，保持不变。

## 待用户实机验收项（NEEDS_USER）
1. 使用候选包重新整理/导出一套含英文语言理解题的题库，用 Typora / Obsidian / VS Code 打开验证：大纲为清晰 4 级折叠树、答案区与速查表可折叠、英文原题保留英文题干与选项。
2. 手机/平板浏览器打开同步端页面，向下滚动长答案验证顶栏（主题切换、连接状态与核心解题快捷键）固定不滚走，默认折叠态常驻核心解题快捷键，点击展开显示全部快捷键。
