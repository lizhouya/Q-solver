# Change 047 — 验证记录

验证日期：2026-11-29  
所在分支：`dev/qsolver-custom`

## 1. 自动化验证矩阵

| 验证项 | 命令 / 对象 | 结果 | 说明 |
|---|---|---|---|
| Go 全量单测 | `go test ./... -count=1` | **PASS** | 全部 14 个有测试包通过（含新增 `pkg/config/routing_test.go`、`pkg/llm/router_test.go`、`app/routing_test.go`） |
| Go 静态检查 | `go vet ./...` | **PASS** | 无告警 |
| Go 全量编译 | `go build ./...` | **PASS** | 全部包编译通过 |
| Go 模块校验 | `go mod verify` | **PASS** | `all modules verified`（未新增依赖） |
| Go 竞态检测 | `go test -race ./...` | **BLOCKED** | 历史 Windows 环境已知限制（`0xc0000139`），未宣称通过 |
| 前端回归测试（21 项） | `frontend/*_test.mjs` | **PASS** | 含新增 `frontend/model_routing_regression_test.mjs` 与全部既有 20 项回归测试 |
| 同步端 DOM 测试 | `node pkg/mobile/web_dom_test.mjs` | **PASS** | 3 组断言全通过 |
| 前端生产构建 | `npm --prefix frontend run build` | **PASS** | Vite 4.5.14，138 modules，`dist/` 构建耗时 2.80s |
| Diff 格式校验 | `git diff --check` | **PASS** | 无空白错误 |
| 候选版 EXE 构建 | `wails@v2.11.0 build -s -o Q-Solver-candidate-change047.exe ... -tags prod` | **PASS** | 产出至 `build/bin/testing/current/` |

## 2. 候选产物与边界核验

- **候选文件路径**：`build/bin/testing/current/Q-Solver-candidate-change047.exe`
- **大小**：`42,693,120` 字节
- **SHA-256**：`49A6F777375394BA3E8CAA622DBE01A4F0902CBC2C00800CDAD91B4560715B07`
- **链接模块**：`dep github.com/wailsapp/wails/v2 v2.11.0`
- **旧候选归档**：`build/bin/archive/transient/Q-Solver-candidate-change046.exe`（SHA-256 `ECA723A5A8D8FADFFD7595FB3F0D102D540687C0248CAC0D3D12926EEB144D0A`）
- **根目录稳定版**：`build/bin/Q-Solver.exe`（SHA-256 `2885358371510B827ACE560C354FEE8775BECEB47555D7CE654B0FBE3EB1F15B`，与 `Q-Solver-stable-before-test.exe` 完全一致，未覆盖）
- **受保护文件漂移**：`DRIFT_COUNT=0`（`go.mod`、`go.sum`、`frontend/package.json`、`frontend/package-lock.json`、`wails.json`、`frontend/wailsjs/**` 及 `build/bin/releases/**` 零改动）

## 3. 待人工实测项（NEEDS_USER）

1. 启动 `build/bin/testing/current/Q-Solver-candidate-change047.exe`，打开「设置 → 模型与 API」，验证「创建 API」与「模式编排」双子界面切换与布局表现。
2. 在「创建 API」中新建并保存至少 2～3 条不同厂商/模型 API 连接（输入地址、密钥、点击「导入 / 刷新候选模型」、保存）。
3. 在「模式编排」中为主模型、辅模型、备用模型分别指定连接并保存；使用全局快捷键 `Ctrl+Shift+M`（或点击顶部栏模式胶囊）在 `仅主模型 → 主备回退 → 智能对冲 → 双路竞速` 间轮换，确认 Toast 与顶部栏同步更新。
4. 实测真实解题：验证双路竞速/智能对冲胜出提示，以及故意令主模型鉴权失败（401）或触发限流（429）时自动无缝回退到辅/备用模型且历史记录照常入库。
