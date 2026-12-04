# 04-validation — 验证记录

## 自动化验证（全部在最终修复后重跑通过）
- `npm --prefix frontend run build`：**PASS**（`✓ built in 2.68s`）
- `go test ./... -count=1`：**PASS**（全部 23 个 Go 包通过，含 `pkg/questionbank` 与 `app` 新增用例）
- `go vet ./...`：**PASS**
- `go build ./...`：**PASS**
- `go mod verify`：**PASS**（`all modules verified`，`go.mod`/`go.sum` 无改动）
- 全量前端回归测试（22 个 `frontend/*_test.mjs` + `pkg/mobile/web_dom_test.mjs`）：**PASS**（`23/23` 通过）
- `git diff --check`：**PASS**
- `go test -race ./...`：**BLOCKED**（Windows 宿主既有 `-race` 运行时 `0xc0000139` 阻塞，未宣称通过）

## 候选构建产物
- 路径：`build/bin/testing/current/Q-Solver-candidate-change062.exe`
- 大小：`43,606,016` bytes
- SHA-256：`DBA86155E2C906CAE1C7CB266B4CCFB74363E7BC1AA398D1512CA1FA3614653E`
- Wails 依赖核验：`github.com/wailsapp/wails/v2 v2.11.0`
- 稳定版 `build/bin/Q-Solver.exe`：未覆盖，保持不变。
- 注：`build/bin/testing/current/Q-Solver-candidate-change061.exe` 当前正被用户运行占用，未强行终止或删除。

## 待用户实机验收项（NEEDS_USER）
- 打开候选包，在「导出题库」弹窗勾选「调用模型整理」，验证补充要求输入框展示、字数统计、超限拦截、带自定义要求调用模型整理实际效果，以及取消勾选/关闭弹窗/完成整理后的隐藏与清空行为。
