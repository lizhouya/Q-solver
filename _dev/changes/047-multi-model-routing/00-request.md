# Change 047 — 多模型编排、双子界面与快捷键模式轮换

## 1. 需求背景

用户提出对模型调用架构和前端「模型与 API」配置界面的优化诉求：

1. **多模型调用编排**（参考 LangChain Runnable/Fallback/Parallel 理念，在 Go 原生架构下零额外第三方依赖实现）：
   - 支持配置**两路模型（主模型 + 辅模型）+ 备用模型（兜底）**；
   - 支持双路竞速（谁先吐有效结果用谁并取消另一路）、智能对冲、以及在遇到 `429` 限流、`401/403` 鉴权失败、`5xx` 不可用、超时、断流、空响应时自动回退到备用模型；
   - 保持现有题库与历史记录能力不受影响，并允许直接接入各个厂商兼容 API 并持久化保存。
2. **前端「模型与 API」拆分为两个清晰子界面**：
   - **子界面 1「创建 API」**：输入请求地址、API Key、协议模式与预设，导入/刷新接口模型列表，测试连接，并保存为可复用的连接配置（Profile）；
   - **子界面 2「模式编排」**：从已保存的连接配置中选择具体使用的**主模型、辅模型与备用模型**，配置**四种调用模式**（仅主模型 / 主备回退 / 智能对冲 / 双路竞速）及延迟/超时参数，并查看/触发快捷键轮换。
3. **快捷键轮换四种模式**：
   - 新增可配置的全局快捷键（Windows 默认 `Ctrl+Shift+M`，macOS 预设 `⌘⇧M`），按键即时在四种模式间循环切换并持久化、立即生效且给出视觉反馈。

## 2. 目标与边界

- **范围内**：
  - `pkg/config`：新增多模型编排字段、校验、默认值、删除 Profile 时联动清理引用，以及 `cycle_routing_mode` 快捷键默认配置与历史配置安全迁移；
  - `pkg/llm`：新增原生 Go `RouterProvider`（`single` / `fallback` / `hedged` / `race`），支持 Winner-Takes-All 流式缓冲与即时取消败者、首字超时切换、用户取消零回退、自动去重及路由胜出通知回调，并接入 `llm.Service`；
  - `pkg/shortcut` & `app`：响应 `cycle_routing_mode` 快捷键，后端原子轮换模式并广播 `routing-mode-changed` 与 Toast；同步手机端快捷键提示；
  - `frontend`：在「模型与 API」页签中实现「创建 API」与「模式编排」双子界面切换，新增 `ModelRoutingPanel.vue`，在 `settings.js`、`App.vue`、`TopBar.vue` 中接入编排状态、快捷键显示与实时切换反馈，并新增前端回归测试。
- **范围外**：
  - 不引入 Python LangChain、不引入 `langchaingo` 或任何新 Go/NPM 依赖（`go.mod`、`go.sum`、`frontend/package.json` 保持不变）；
  - 不修改官方基线 `main` 分支；
  - 未获用户明确授权前，不执行 `git add` / `git commit` / `git push` / `release`，不覆盖根目录稳定版 `build/bin/Q-Solver.exe`。

## 3. 验收标准

1. **后端路由单元测试**：覆盖 `single`、`fallback`（含 429/401/5xx/空响应回退）、`hedged`（超时/早错拉起辅路）、`race`（双路竞速首字胜出并立即取消败者、两路皆败回退兜底）、`context.Canceled`（用户取消绝不回退）、首字超时触发切换、重复 Profile 去重。
2. **配置与快捷键测试**：覆盖新字段默认值与校验、删除被引用 Profile 自动清空引用、`cycle_routing_mode` 默认键及老配置迁移不覆盖用户自定义、冲突降级未绑定、快捷键轮换顺序 `single -> fallback -> hedged -> race -> single`。
3. **前端与构建验证**：现有全部 `frontend/*_test.mjs`、新增 `frontend/model_routing_regression_test.mjs`、`node pkg/mobile/web_dom_test.mjs`、`npm --prefix frontend run build`、`go test ./... -count=1`、`go vet ./...`、`go build ./...`、`go mod verify` 全通过。
4. **候选构建**：按产物政策产出 `build/bin/testing/current/Q-Solver-candidate-change047.exe` 并校验 `v2.11.0` 与 SHA-256；真实多厂商 API 与 GUI 热键实测记为 `NEEDS_USER`。
