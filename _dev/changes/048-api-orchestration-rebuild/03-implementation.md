# Change 048 — 实现过程记录

实施日期：2026-11-29  
所在分支：`dev/qsolver-custom`

## 1. 后端多模型 API 仓库与 `(ProfileID, Model)` 编排重建

- 修改 [`pkg/config/config.go`](../../../pkg/config/config.go)、[`pkg/config/connection_profiles.go`](../../../pkg/config/connection_profiles.go)、[`pkg/config/routing.go`](../../../pkg/config/routing.go)、[`pkg/config/manager.go`](../../../pkg/config/manager.go)：
  - `ConnectionProfile` 新增 `ProviderID`（厂商标识）与 `ImportedModels []string`（单条 API 最多保存 200 个已导入模型，自动清洗去重并与默认 `Model` 保持一致）。
  - `Config` 新增 `PrimaryModel`、`SecondaryModel`、`FallbackModel`；`ApplyProfileToActiveConnection` 保留同连接显式 `PrimaryModel`；删除连接时联动清空对应槽位 ID 与模型名。
  - `UpdateFromJSON` 支持 `skipConnectionUpsert` 与 `primaryConnectionProfileId`，使「保存全部设置」保存全局设置与模式编排时不会串改「创建 API」未保存表单。
- 修改 [`pkg/llm/router.go`](../../../pkg/llm/router.go)：
  - `NewRoutedProvider` 与 `buildRouteCandidate` 支持按 `(ProfileID, Model)` 构建与去重，使**同一个多模型 API 接口（如 OpenRouter / CCR）分配不同模型时可真正并发竞速/对冲/回退**。
- 修改 [`app/connection_profiles.go`](../../../app/connection_profiles.go) 与 [`app/routing.go`](../../../app/routing.go)：
  - `ConnectionProfileSummary` / `ConnectionProfileDraft` 扩展 `providerId`、`models` 与 `activate`；仓库保存（`activate: false`）在已有主连接时不抢占当前主模型；
  - 新增 `SaveOrchestrationSettings` 独立保存主/辅/备 `(API, Model)` 编排与策略参数；`countConfiguredRoutingLanes` 同步按 `(ProfileID, Model)` 去重。
- 补充后端单测：[`pkg/config/routing_test.go`](../../../pkg/config/routing_test.go)、[`pkg/llm/router_test.go`](../../../pkg/llm/router_test.go)、[`app/routing_test.go`](../../../app/routing_test.go)。

## 2. 前端双子界面整体重建

- 新增 [`frontend/src/utils/api-providers.js`](../../../frontend/src/utils/api-providers.js)：集中定义 14 种常用厂商/网关目录（OpenAI、Claude 原生、Gemini 兼容、DeepSeek、OpenRouter、硅基流动、阿里百炼、智谱 GLM、Kimi、火山方舟、Ollama、CCR 本地网关、自定义兼容、自定义模板）及厂商自动识别。
- 重构 [`frontend/src/components/ConnectionProfileManager.vue`](../../../frontend/src/components/ConnectionProfileManager.vue)：移除旧版「已配置连接」下拉框，改为顶部紧凑的 **「已保存 API」卡片栏**（显示厂商标签、主机、已导入模型数量、Key 状态、`主`/`辅`/`备` 角色角标与 `+ 新建 API` 按钮，支持内联二次确认删除，禁用 `confirm()`）。
- 重构 [`frontend/src/components/ProviderSelect.vue`](../../../frontend/src/components/ProviderSelect.vue)：将 **自选厂商芯片网格** 放在第一步，恢复原生四协议选择（`openai_chat`、`anthropic_messages`、`openai_responses`、`custom_json`），高级设置继续默认折叠且保持窄窗 `min-width: 0` 防溢出。
- 重构 [`frontend/src/components/SettingsModal.vue`](../../../frontend/src/components/SettingsModal.vue)：
  - 「创建 API」子界面支持一键导入模型后搜索筛选、复选框多选、全选筛选结果、已加入模型芯片管理（点击设为默认测试模型 / 点 `×` 移除）以及手动追加模型，保存按钮改为「保存 API 设置（入库）」（`activate: false`）。
- 重构 [`frontend/src/components/ModelRoutingPanel.vue`](../../../frontend/src/components/ModelRoutingPanel.vue)：
  - 主模型 / 辅模型 / 备用模型升级为 **`[API 接口] + [具体模型]` 二级联动**（支持手填自定义模型）；同接口选不同模型时给出并行提示，仅同接口且同模型时提示去重；提供独立的「保存模式编排」按钮。
- 更新 [`frontend/src/stores/settings.js`](../../../frontend/src/stores/settings.js) 与 [`frontend/src/services/api.js`](../../../frontend/src/services/api.js) 以及 5 项前端回归测试以匹配重建契约。
