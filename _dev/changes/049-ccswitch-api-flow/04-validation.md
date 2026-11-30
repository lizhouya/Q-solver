# Change 049 — 验证记录

验证日期：2026-11-29  
所在分支：`dev/qsolver-custom`

## 1. 自动化验证矩阵

| 验证项 | 命令 / 对象 | 结果 | 说明 |
|---|---|---|---|
| Go 全量单测 | `go test ./... -count=1` | **PASS** | 全部 14 个测试包通过 |
| Go 静态检查 | `go vet ./...` | **PASS** | 无告警 |
| Go 全量编译 | `go build ./...` | **PASS** | 全部包编译通过 |
| Go 模块校验 | `go mod verify` | **PASS** | `all modules verified`（未新增第三方依赖） |
| Go 竞态检测 | `go test -race ./...` | **BLOCKED** | 历史 Windows 环境已知限制（`0xc0000139`），未宣称通过 |
| 前端回归测试（21 项） | `frontend/*_test.mjs` | **PASS** | 含 `model_routing_regression_test.mjs` 与同步更新的 3 项前端测试全通过 |
| 同步端 DOM 测试 | `node pkg/mobile/web_dom_test.mjs` | **PASS** | 3 组断言全通过 |
| 前端生产构建 | `npm --prefix frontend run build` | **PASS** | Vite 4.5.14，141 modules，`dist/` 构建耗时 3.66s |
| Diff 格式校验 | `git diff --check` | **PASS** | 无空白错误 |
| 候选版 EXE 构建 | `wails@v2.11.0 build -s -o Q-Solver-candidate-change049.exe ... -tags prod` | **PASS** | 产出至 `build/bin/testing/current/` |

## 2. 候选产物与边界核验

- **候选文件路径**：`build/bin/testing/current/Q-Solver-candidate-change049.exe`
- **大小**：`42,756,608` 字节
- **SHA-256**：`40CE66ACF8129B07AC1FBA60C395246B5AE0D3C881A576D0A6F2131C3C6299B7`
- **链接模块**：`dep github.com/wailsapp/wails/v2 v2.11.0`
- **旧候选归档**：`build/bin/archive/transient/Q-Solver-candidate-change048.exe`（SHA-256 `9410DD32EABD929EE92A1703BB6E90AB46BCCFCAC8536D3EC83074F0775D664A`）
- **根目录稳定版**：`build/bin/Q-Solver.exe`（SHA-256 `2885358371510B827ACE560C354FEE8775BECEB47555D7CE654B0FBE3EB1F15B`，与 `Q-Solver-stable-before-test.exe` 完全一致，未覆盖）
- **受保护文件漂移**：`DRIFT_COUNT=0`

## 3. 人工实测与稳定版晋升记录（2026-11-30）

- 用户确认模型配置与双子界面编排（Changes 047～049）符合要求，明确授权：
  1. 将 `Q-Solver-candidate-change049.exe` 晋升覆盖为本地稳定版 `build/bin/Q-Solver.exe`（SHA-256 `40CE66ACF8129B07AC1FBA60C395246B5AE0D3C881A576D0A6F2131C3C6299B7`），旧稳定版归档至 `build/bin/archive/superseded/change-049/Q-Solver-before-change049.exe`（SHA-256 `2885358371510B827ACE560C354FEE8775BECEB47555D7CE654B0FBE3EB1F15B`），验证副本归档至 `build/bin/archive/validation/change-049/Q-Solver-candidate-change049.exe`；
  2. 对叠加的 Changes 044～049 执行整合双提交（功能与测试提交 + 治理文档提交），并推送至 `origin/dev/qsolver-custom`（不涉及 `main` / `upstream` / Release）。
- 注：Windows `go test -race` 仍受环境阻塞（`0xc0000139`），已如实记录，未宣称通过。
