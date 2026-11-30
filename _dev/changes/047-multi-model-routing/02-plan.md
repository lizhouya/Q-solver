# Change 047 — 实施方案

## 1. 配置与数据模型（`pkg/config`）

1. **`pkg/config/routing.go`**（新增）及 **`pkg/config/config.go`**、**`pkg/config/connection_profiles.go`**、**`pkg/config/manager.go`**：
   - 定义 4 种模式常量与轮换序列：`single` → `fallback` → `hedged` → `race` → `single`。
   - 在 `Config` 新增 5 个非敏感字段：
     - `RoutingStrategy string`（默认 `"single"`）
     - `SecondaryConnectionProfileID string`
     - `FallbackConnectionProfileID string`
     - `HedgeDelayMs int`（默认 `3000`，有效范围 `500..30000`）
     - `FirstTokenTimeoutMs int`（默认 `15000`，有效范围 `3000..120000`）
   - 提供 `NormalizedRoutingSettings()` / `NextRoutingStrategy()` / `RoutingStrategyLabel()` / `ResolveRoutingLaneConfig()`，在 `Validate()` 中校验枚举和数值范围，并在 `NormalizedConnectionSettings()` 中补齐缺省值，保证老配置文件无痛升级。
   - 在 `DeleteConnectionProfile()` 中，若被删连接 ID 正被 `SecondaryConnectionProfileID` 或 `FallbackConnectionProfileID` 引用，自动清空该引用。
   - 新增默认快捷键 `cycle_routing_mode`：Windows 为 `{ComboID: "77+160+162", KeyName: "Ctrl+Shift+M"}`，macOS 为 `{ComboID: "Cmd+Shift+M", KeyName: "⌘⇧M"}`，并在 `ConfigManager.Load()` 中通过 `migrateDefaultShortcut` 安全迁移。

## 2. Go 原生多模型路由器（`pkg/llm`）

1. **`pkg/llm/router.go`**（新增）与 **`pkg/llm/router_test.go`**（新增）：
   - 实现 `RouterProvider`（实现 `llm.Provider` 接口），接收 `Primary`、`Secondary`、`Fallback` 三条 `RouteCandidate`（各自封装 Profile ID / 名称 / 模型 / `Provider`）及策略参数与 `OnRouteEvent` 回调。
   - **流式执行语义 (`GenerateContentStream`)**：
     - `single`：直接调用主路，无额外开销。
     - `fallback`：依次尝试 `Primary` → `Secondary` → `Fallback`。
     - `race`：若存在有效 `Secondary`，并发启动 `Primary` 与 `Secondary`，各自在抢占成功前缓冲 chunk；首个产生非空 `ChunkContent`（或非流式返回非空正文）的通道原子胜出，回放缓冲 chunk 并立即取消另一路 context；若首字前均失败（且父 `ctx` 未取消），自动执行 `Fallback`。
     - `hedged`：若存在有效 `Secondary`，先启动 `Primary`；若在 `HedgeDelayMs` 内未产出首字或提前失败，立即启动 `Secondary` 并行竞速（复用同一 Winner-Takes-All 逻辑）；两路皆败再执行 `Fallback`。
     - **首字超时保护**：当仍有备用候选路时，对当前通道设置 `FirstTokenTimeoutMs` 首字看门狗，一旦收到首字立即取消该看门狗，不中断长正文输出；超时则取消该路并切换下一路。
     - **取消与故障判定**：父 `ctx` 取消（`context.Canceled` / `ErrorCancelled`）立即中止所有通道，绝不回退；429/401/403/404/5xx/超时/网络/TLS/额度不足/空响应/中断/格式异常等均允许自动回退到其余候选通道。
     - **去重与脱敏**：跳过与前序通道重复的 Profile ID；日志和路由事件绝不包含 API Key、请求头或隐私正文。
   - **非流式执行语义 (`GenerateContent`)**：当 `model == ""` 且非 `single` 时按候选链顺序自动回退；显式指定 `model` 时直接走主路。
2. **`pkg/llm/service.go`**：
   - 新增 `NewRoutedProvider(cfg, onRoute)`，在 `Service` 中支持注入路由事件回调并在 `updateProviderLocked()` 中自动装配 `RouterProvider`；单连接验证与模型目录拉取仍走独立的 `NewProvider`。

## 3. 应用层快捷键轮换与实时广播（`pkg/shortcut` + `app`）

1. **`pkg/shortcut/service.go`**：
   - 增加 `case "cycle_routing_mode":`，通过可选接口 `interface{ CycleRoutingMode() }` 安全回调 `App.CycleRoutingMode()`，不破坏任何既有 `ServiceDelegate` mock。
2. **`app/routing.go`**（新增）& **`app/app.go`** & **`app/mobile.go`**：
   - `App.CycleRoutingMode()`：经 `configManager.Patch` 将 `RoutingStrategy` 循环切换至下一模式，发出 `routing-mode-changed` 事件与简洁 Toast（包含模式名与生效路径概要），供前端实时同步。
   - `App.Startup()`：向 `llmService` 注册路由切换通知回调，当真实解题过程中发生回退/对冲/竞速切换至非主路模型时发出轻量 Toast 与日志。
   - `app/mobile.go`：在 `mobileShortcutHintDefinitions` 中新增 `{"切换模型模式", []string{"cycle_routing_mode"}}`。

## 4. 前端双子界面与模式控制（`frontend/src`）

1. **`frontend/src/stores/settings.js`**：
   - 在 `settings`/`tempSettings`/`applyConfig`/`buildConfigToSave` 中接入 `routingStrategy`、`secondaryConnectionProfileId`、`fallbackConnectionProfileId`、`hedgeDelayMs`、`firstTokenTimeoutMs`（不污染 `connectionDraft()` 与 `saveConnectionSettings()` 的 12 字段契约）。
   - 在 `allShortcutActions` 中添加 `cycle_routing_mode`（`切换模型模式`，默认 `Ctrl+Shift+M` / `⌘⇧M`），新增 `cycleRoutingShortcut`、`routingStrategyMeta`、`routingStrategyLabel`、`applyRoutingModeEvent()`、`cycleRoutingMode()` 方法。
   - 删除连接记录后同步清理本地 `tempSettings`/`settings` 中对该 ID 的辅/备引用。
2. **`frontend/src/components/ProviderSelect.vue`**：
   - 保留现有预设契约的同时，补充常用多厂商 OpenAI 兼容预设（DeepSeek、OpenRouter、硅基流动 SiliconFlow、Ollama 本地），均仅填充草稿不自动联网。
3. **`frontend/src/components/ModelRoutingPanel.vue`**（新增）：
   - 呈现**两路模型（主模型 + 辅模型）+ 备用模型**选择器（复用已保存 `connectionProfiles`，展示名称/协议/地址/模型），并提供「前往创建 API」快捷入口。
   - 呈现**四种模式控制卡片**（仅主模型 / 主备回退 / 智能对冲 / 双路竞速）、对冲延迟与首字超时数值输入、以及**快捷键轮换控制条**（显示当前快捷键、一键立即轮换测试、跳转常规快捷键录制）。
4. **`frontend/src/components/SettingsModal.vue`**：
   - 在 `ui.activeTab === 'api'` 顶部新增清晰的双子界面分段切换：**「创建 API」** 与 **「模式编排」**；
   - 「创建 API」子界面完整保留 `<ConnectionProfileManager>`、`<ProviderSelect>`、`<ModelSelect>`、导入/刷新模型、测试连接与保存 API 设置；
   - 「模式编排」子界面挂载 `<ModelRoutingPanel>`，并保持 `saveAllSettings` 与现有回归测试完全兼容。
5. **`frontend/src/components/TopBar.vue`** & **`frontend/src/App.vue`**：
   - `App.vue` 监听 `routing-mode-changed` 事件实时更新 `settingsStore`；
   - `TopBar.vue` 在顶部栏展示紧凑的模型模式胶囊（可点击快速轮换，悬停显示快捷键提示）并在运行状态弹窗展示当前编排模式，不改动既有 5 个 `<kbd>` 快捷键提示。

## 5. 风险与回滚预案

- **风险 1**：现有 20 个前端回归测试对 `settings.js`、`SettingsModal.vue`、`TopBar.vue` 有细粒度断言 → 严格保持既有字段与 DOM 文本契约，并通过新增 `frontend/model_routing_regression_test.mjs` 全量验证。
- **风险 2**：竞速/对冲并发写入流式回调引发竞态或乱序 → 使用单互斥锁 + 通道独立缓冲区 + 原子 winner 标记，确保任一时刻至多一个通道向 `onChunk` 输出，败者被立即 `cancel()` 且其后续 chunk 直接丢弃。
- **回滚**：参见 `05-rollback.md`，可直接回退本 Change 涉及文件或切换到 `build/bin/Q-Solver.exe` 稳定版。
