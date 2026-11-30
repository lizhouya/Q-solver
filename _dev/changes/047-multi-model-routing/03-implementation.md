# Change 047 — 实现过程记录

实施日期：2026-11-29  
所在分支：`dev/qsolver-custom`

## 1. 后端多模型配置与快捷键迁移（`pkg/config`）

- 新增 [`pkg/config/routing.go`](../../../pkg/config/routing.go)：
  - 定义四种编排模式常量（`single`、`fallback`、`hedged`、`race`）、轮换顺序（`RoutingStrategyOrder`）、中文显示名（`RoutingStrategyLabel`）、缺省值补齐（`ApplyRoutingDefaults`）、范围校验（`ValidateRoutingSettings`）以及 Profile 转独立 `Config` 工具（`ConfigFromConnectionProfile`）。
- 修改 [`pkg/config/config.go`](../../../pkg/config/config.go)：
  - 在 `Config` 结构新增 `RoutingStrategy`、`SecondaryConnectionProfileID`、`FallbackConnectionProfileID`、`HedgeDelayMs`、`FirstTokenTimeoutMs`（均为非敏感字段）；
  - 在 `getDefaultShortcutsForOS` 为 Windows 新增 `cycle_routing_mode` 默认键 `Ctrl+Shift+M`（`77+160+162`），macOS 预设 `⌘⇧M`（`Cmd+Shift+M`）；
  - 在 `Validate()` 中接入 `ValidateRoutingSettings`。
- 修改 [`pkg/config/connection.go`](../../../pkg/config/connection.go)、[`pkg/config/connection_profiles.go`](../../../pkg/config/connection_profiles.go)、[`pkg/config/manager.go`](../../../pkg/config/manager.go)：
  - 归一化阶段自动补齐路由默认值；
  - 删除连接 Profile 时自动清空 `SecondaryConnectionProfileID` / `FallbackConnectionProfileID` 对该 ID 的引用；
  - `Load()` 通过 `migrateDefaultShortcut` 为旧配置文件安全补充 `cycle_routing_mode`，不覆盖用户自定义，冲突时降级未绑定。
- 新增 [`pkg/config/routing_test.go`](../../../pkg/config/routing_test.go)。

## 2. Go 原生多模型路由器（`pkg/llm`）

- 新增 [`pkg/llm/router.go`](../../../pkg/llm/router.go)：
  - 实现 `RouterProvider`（实现 `llm.Provider` 接口）与 `NewRoutedProvider(cfg, onRoute)`；
  - **单路（`single`）**：直连主模型，零额外开销；
  - **主备回退（`fallback`）**：按 `Primary → Secondary → Fallback` 顺序执行，首字前缓冲 chunk，遇到 `429`、`401/403`、`5xx`、超时、网络、额度不足、空响应或中断时无缝回退；
  - **智能对冲（`hedged`）**：先启动主模型；若超过 `HedgeDelayMs` 仍无首字或主路提前报错，立即并行拉起辅模型，首个产生有效正文的通道原子胜出、回放缓冲并立即 `cancel()` 败者；两路均失败则走备用模型；
  - **双路竞速（`race`）**：主路与辅路同时发起，Winner-Takes-All 抢占流式输出并取消败者，两路皆败自动回退备用模型；
  - 严格约束：父 `ctx` 取消（用户主动中断）绝不回退；已向界面输出正文后不再拼接其他模型；自动去重相同 Profile ID；仅存在兜底通道时启用首字超时看门狗；日志与事件严格脱敏。
- 修改 [`pkg/llm/service.go`](../../../pkg/llm/service.go)：
  - `updateProviderLocked()` 改用 `NewRoutedProvider`，新增 `SetRouteObserver()` 供应用层接收切换通知。
- 新增 [`pkg/llm/router_test.go`](../../../pkg/llm/router_test.go)。

## 3. 应用层快捷键轮换与同步端提示（`pkg/shortcut` + `app`）

- 修改 [`pkg/shortcut/service.go`](../../../pkg/shortcut/service.go)：处理 `cycle_routing_mode` 动作，使用可选接口断言安全回调 `CycleRoutingMode()`，不破坏既有 `ServiceDelegate` mock。
- 新增 [`app/routing.go`](../../../app/routing.go) 与 [`app/routing_test.go`](../../../app/routing_test.go)：
  - `CycleRoutingMode()` 与 `SetRoutingMode()` 通过 `configManager.Patch` 原子持久化模式并广播 `routing-mode-changed` 事件与 Toast；
  - `handleLLMRouteDecision()` 在真实解题发生回退/对冲/竞速切换时发出脱敏 Toast 提示。
- 修改 [`app/app.go`](../../../app/app.go) 注册路由事件回调；修改 [`app/mobile.go`](../../../app/mobile.go) 为同步端补充「切换模型模式」快捷键提示。

## 4. 前端双子界面、模式编排与实时交互（`frontend/src`）

- 修改 [`frontend/src/services/api.js`](../../../frontend/src/services/api.js) 与 [`frontend/src/stores/settings.js`](../../../frontend/src/stores/settings.js)：接入多模型编排配置、四模式定义、`cycle_routing_mode` 快捷键、删除 Profile 时联动清空辅/备引用、以及 `applyRoutingModeEvent` / `cycleRoutingMode`。
- 修改 [`frontend/src/components/ProviderSelect.vue`](../../../frontend/src/components/ProviderSelect.vue)：补充 DeepSeek、OpenRouter、硅基流动 SiliconFlow、Gemini OpenAI 兼容、Ollama 等 OpenAI 兼容快捷预设（仍保持仅填草稿不自动联网）。
- 新增 [`frontend/src/components/ModelRoutingPanel.vue`](../../../frontend/src/components/ModelRoutingPanel.vue)：提供主模型 + 辅模型 + 备用模型下拉编排、实时链路预览、四种模式卡片选择、对冲延迟与首字超时设置、以及快捷键轮换控制条。
- 修改 [`frontend/src/components/SettingsModal.vue`](../../../frontend/src/components/SettingsModal.vue)：将「模型与 API」拆分为「创建 API」与「模式编排」双子界面，同时保留所有既有回归测试契约（`ConnectionProfileManager`、`刷新候选模型`、`<ModelSelect :active="...">`、`saveAllSettings`）。
- 修改 [`frontend/src/App.vue`](../../../frontend/src/App.vue) 与 [`frontend/src/components/TopBar.vue`](../../../frontend/src/components/TopBar.vue)：监听 `routing-mode-changed` 事件，并在顶部栏展示可点击轮换的模型模式胶囊及运行状态模式说明。
- 新增 [`frontend/model_routing_regression_test.mjs`](../../../frontend/model_routing_regression_test.mjs)。
