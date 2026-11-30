# Change 047 — 回滚预案

## 1. 代码回滚

本 Change 未获授权前不执行任何 Git 提交。如需回滚，仅撤销本 Change 修改的文件并删除新增文件：
- 新增文件：`pkg/config/routing.go`、`pkg/config/routing_test.go`、`pkg/llm/router.go`、`pkg/llm/router_test.go`、`app/routing.go`、`app/routing_test.go`、`frontend/src/components/ModelRoutingPanel.vue`、`frontend/model_routing_regression_test.mjs`。
- 修改文件：`pkg/config/config.go`、`pkg/config/connection_profiles.go`、`pkg/config/manager.go`、`pkg/llm/service.go`、`pkg/shortcut/service.go`、`app/app.go`、`app/mobile.go`、`frontend/src/services/api.js`、`frontend/src/stores/settings.js`、`frontend/src/components/ProviderSelect.vue`、`frontend/src/components/SettingsModal.vue`、`frontend/src/components/TopBar.vue`、`frontend/src/App.vue`。

## 2. 二进制回滚

- 根目录稳定版 `build/bin/Q-Solver.exe` 在候选版本未获用户实测认可与晋升授权前保持完全不动。
- 如需恢复运行旧版，直接运行 `build/bin/Q-Solver.exe`（或 `build/bin/testing/current/Q-Solver-stable-before-test.exe`）。

## 3. 配置兼容性

- 新增配置字段均带默认值与 `omitempty`，旧版本读取含新字段的配置 JSON 时会自动忽略未知键，不会破坏原有配置。
