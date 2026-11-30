# 验证记录 04

## 构建与自动测试验证（2026-11-28，Windows 11 / PowerShell，分支 `dev/qsolver-custom`）

| 命令 | 退出码 | 结果 | 备注 |
|---|---|---|---|
| `go test ./pkg/domain -count=1 -v` | 0 | PASS | 7/7 通过（含新增 `TestSystemBehaviorPromptBilingualAndSpeakingContract`、`TestSpeedPromptSupportsBilingualConciseOutput`） |
| `node pkg/mobile/web_dom_test.mjs` | 0 | PASS | 含新增同步端双语配对、变体标签、流式单边、XSS 转义、表格滚动容器与响应式 CSS 断言 |
| `frontend/*_test.mjs`（全部 20 份） | 0 | PASS | 含新增 `bilingual_layout_regression_test.mjs` 与原有 19 份回归测试全通过 |
| `npm --prefix frontend run build` | 0 | PASS | Vite v4.5.14 生产构建成功（3.65s，136 modules） |
| `go test ./... -count=1` | 0 | PASS | 仓库全部 Go 测试包（`app`、`answersummary`、`config`、`domain`、`llm`、`llm/protocol`、`mobile`、`questionbank`、`resume`、`shortcut`、`solution`、`state`、`task`、`tray`、`window`）全部通过 |
| `go vet ./...` | 0 | PASS | 无告警、无错误 |
| `go build ./...` | 0 | PASS | 全包编译通过 |
| `go mod verify` | 0 | PASS | `all modules verified` |
| `git diff --check` | 0 | PASS | 无空白符/冲突标记问题 |
| `wails build`（叠加候选打包） | 0 | PASS | 2026-11-29 同步端卡片 1:1 对齐后重打固定 Wails v2.11.0 候选 `build/bin/testing/current/Q-Solver-candidate-change045.exe`（42,600,960 字节，SHA-256 `0E485E36BEECF6104DF135146486022BB49341893DDDD0C387218B9E651D4D85`；上一轮候选已归档至 `archive/transient/Q-Solver-candidate-change045-rev1.exe`），未覆盖稳定版与 `releases/` |
| `go test -race ./...` | 未执行 | NOT_RUN | 沿用项目已知 Windows race 环境限制（未宣称通过） |

## 验收标准对照

- [x] `pkg/domain/prompts.go` 全局系统规则明确英文题/英语解答触发双语，普通中文题维持简体中文、不破坏非解题场景边界。
- [x] 全局系统规则明确英语口语/开放题默认大学英语四六级（CET-4/CET-6）左右自然表达、分段简短、`**EN:**` / `**ZH:**` 成对输出并与 `## 最终答案汇总` 兼容。
- [x] `gen-speed` 同步支持英文题/英语解答简洁双语输出并保留选择题映射核对。
- [x] 桌面端双语卡片、流式单边、代码块保护、表格横向滚动及宽/窄容器自适应排版与回归测试通过。
- [x] 同步端双语卡片、XSS 转义、表格横向滚动、手机竖屏/平板/副屏自适应排版与 DOM 回归测试通过。
- [x] Go 全量测试/vet/build/依赖校验、20 项前端回归、同步端回归与 Vite build 全部通过。
- [ ] Windows GUI（宽窗/窄悬浮窗）、同步端（手机竖屏/平板/副屏）及真实视觉模型英语口语题实机体验：`NEEDS_USER`。

## 回归与副作用检查

- `pkg/answersummary`、`pkg/solution`、`pkg/mobile`、`app` 及原有 19 项前端回归测试无任何失败。
- `go.mod`、`go.sum`、`frontend/package.json`、`frontend/package-lock.json`、`frontend/wailsjs/**`、`wails.json`、`build/bin/**` 均未改动。
- 未读取或修改用户个人配置与密钥；无真实在线模型调用。

## 结论

- 自动测试与构建门禁全部通过；因包含 `NEEDS_USER` 人工/真实模型验收项且尚未获提交授权，Change 044 保持“进行中 / 待人工验收 / 待提交”状态，**不标记正式 Close**。
