# Change 048 — 验证记录

验证日期：2026-11-29  
所在分支：`dev/qsolver-custom`

## 1. 自动化验证矩阵

| 验证项 | 命令 / 对象 | 结果 | 说明 |
|---|---|---|---|
| Go 全量单测 | `go test ./... -count=1` | **PASS** | 全部 14 个测试包通过（含多模型仓库、`activate: false`、同接口不同模型路由、`SaveOrchestrationSettings` 等新增单测） |
| Go 静态检查 | `go vet ./...` | **PASS** | 无告警 |
| Go 全量编译 | `go build ./...` | **PASS** | 全部包编译通过 |
| Go 模块校验 | `go mod verify` | **PASS** | `all modules verified`（未新增第三方依赖） |
| Go 竞态检测 | `go test -race ./...` | **BLOCKED** | 历史 Windows 环境已知限制（`0xc0000139`），未宣称通过 |
| 前端回归测试（21 项） | `frontend/*_test.mjs` | **PASS** | 含 `model_routing_regression_test.mjs` 与按新架构同步更新的 4 项 API/连接测试全通过 |
| 同步端 DOM 测试 | `node pkg/mobile/web_dom_test.mjs` | **PASS** | 3 组断言全通过 |
| 前端生产构建 | `npm --prefix frontend run build` | **PASS** | Vite 4.5.14，139 modules，`dist/` 构建耗时 4.13s |
| Diff 格式校验 | `git diff --check` | **PASS** | 无空白错误 |
| 候选版 EXE 构建 | `wails@v2.11.0 build -s -o Q-Solver-candidate-change048.exe ... -tags prod` | **PASS** | 产出至 `build/bin/testing/current/` |

## 2. 候选产物与边界核验

- **候选文件路径**：`build/bin/testing/current/Q-Solver-candidate-change048.exe`
- **大小**：`42,740,224` 字节
- **SHA-256**：`9410DD32EABD929EE92A1703BB6E90AB46BCCFCAC8536D3EC83074F0775D664A`
- **链接模块**：`dep github.com/wailsapp/wails/v2 v2.11.0`
- **旧候选归档**：`build/bin/archive/transient/Q-Solver-candidate-change047.exe`（SHA-256 `49A6F777375394BA3E8CAA622DBE01A4F0902CBC2C00800CDAD91B4560715B07`）
- **根目录稳定版**：`build/bin/Q-Solver.exe`（SHA-256 `2885358371510B827ACE560C354FEE8775BECEB47555D7CE654B0FBE3EB1F15B`，与 `Q-Solver-stable-before-test.exe` 完全一致，未覆盖）
- **受保护文件漂移**：`DRIFT_COUNT=0`（`go.mod`、`go.sum`、`frontend/package.json`、`frontend/package-lock.json`、`wails.json`、`frontend/wailsjs/**` 及 `build/bin/releases/**` 零改动）

## 3. 待人工实测项（NEEDS_USER）

1. 启动 `build/bin/testing/current/Q-Solver-candidate-change048.exe`，打开「设置 → 模型与 API」：
   - 在「创建 API」顶部确认「已保存 API」卡片栏样式整洁（显示厂商、模型数、`主`/`辅`/`备` 角标与 `+ 新建 API`）；
   - 点选不同厂商芯片（OpenAI / Claude / Gemini / DeepSeek / OpenRouter / 硅基流动 / 阿里百炼 / 智谱 / Kimi / 火山方舟 / Ollama / CCR / 自定义），确认协议与地址自动带出且不自动联网；
   - 点击「导入 / 刷新候选模型」勾选多个模型，点击「保存 API 设置（入库）」，确认已入库且不会强行替换当前正在使用的主模型。
2. 切到「模式编排」：
   - 验证主模型 / 辅模型 / 备用模型支持「API 接口 → 具体模型」二级联动；
   - 实测同一多模型 API（如 OpenRouter / CCR）分配 2 个不同模型跑「双路竞速」或「智能对冲」，以及按 `Ctrl+Shift+M` 轮换 4 种模式。
