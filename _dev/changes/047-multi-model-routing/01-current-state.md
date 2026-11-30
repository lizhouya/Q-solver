# Change 047 — 现状快照（动手前）

记录时间：2026-11-29  
所在分支：`dev/qsolver-custom`（工作区含未提交的 Change 044 / 045 / 046 预期改动）

## 1. 模型连接与配置现状

- `pkg/config/config.go`：`Config` 已有 `ConnectionProfiles []ConnectionProfile`（上限 20 条）和 `ActiveConnectionProfileID`，但仅支持单一活动连接，尚无多路编排字段（主/辅/备与模式策略）。
- `pkg/config/connection_profiles.go`：`DeleteConnectionProfile` 仅禁止删除当前活动连接，尚未处理其他引用字段。
- `pkg/config/manager.go`：`Load()` 已具备 `migrateDefaultShortcut` 机制用于为旧配置安全补充新快捷键而不覆盖用户配置；`UpdateFromJSON` 以 `NewDefaultConfig()` 为底解析 JSON 并保留 `ConnectionProfiles`。
- `app/settings.go`：`GetSettings()` 返回脱敏后的 `config.Config`（清空凭据与 `ConnectionProfiles`），前端通过 `window.go.app.App.GetSettings()` 接收原始 JSON 对象，不经过 `models.ts` 构造过滤。

## 2. LLM Provider 与解题链路现状

- `pkg/llm/llm.go`：`Provider` 接口包含 `GenerateContentStream`、`GenerateContent`、`GetModels`、`TestChat`。
- `pkg/llm/errors.go`：已具备完整错误码分类（`ErrorRateLimited`、`ErrorAuthentication`、`ErrorPermission`、`ErrorProviderUnavailable`、`ErrorTimeout`、`ErrorNetwork`、`ErrorQuotaExhausted`、`ErrorEmptyResponse`、`ErrorStreamInterrupted`、`ErrorCancelled` 等）。
- `pkg/llm/service.go`：`Service.updateProviderLocked()` 直接调用 `NewProvider(s.config)`，创建单一上游适配器；`app.onConfigChanged` 订阅配置更新并将 `a.llmService.GetProvider()` 注入 `a.solver`。
- `app/solve.go`：预检阶段调用 `llm.NewProvider(solveCfg)` 校验当前主连接合法性。

## 3. 快捷键体系现状

- `pkg/config/config.go`：Windows 默认快捷键占用 F8、Ctrl+J、Ctrl+Shift+J、Ctrl+Shift+X、Ctrl+D、F9、F10、Ctrl+Shift+H、Alt+方向键、Alt+PgUp/PgDn、Shift+C、Ctrl+Shift+N；`Ctrl+Shift+M`（VK `77+160+162`）与 macOS `Cmd+Shift+M`（`⌘⇧M`）均未被占用。
- `pkg/shortcut/service.go`：`handleTrigger` 通过 `switch action` 分发动作；`ServiceDelegate` 接口被多处单测 mock 实现，新增动作若使用可选接口断言（如 `routingModeCycler`）可保持 100% 兼容。
- `app/mobile.go`：`mobileShortcutHintDefinitions` 定义同步端展示的快捷键提示标签。

## 4. 前端设置界面现状

- `frontend/src/components/SettingsModal.vue`：`ui.activeTab === 'api'` 单页平铺展示 `ConnectionProfileManager`、`ProviderSelect`、`ModelSelect` 及连接操作按钮，尚无「创建 API」与「模式编排」子界面切换。
- `frontend/src/stores/settings.js`：维护 `settings`/`tempSettings`、`connectionProfiles`、`shortcuts`/`tempShortcuts`，已受 `connection_profiles_regression_test.mjs`、`unified_api_settings_regression_test.mjs`、`settings_regression_test.mjs`、`shortcut_hint_sync_regression_test.mjs` 等 20 项回归测试保护。
- `frontend/src/components/TopBar.vue`：顶部栏展示 5 个核心快捷键 `<kbd>` 及运行状态弹窗。
