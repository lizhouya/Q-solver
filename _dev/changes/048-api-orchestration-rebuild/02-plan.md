# Change 048 — 整体重建方案

## 1. 后端数据模型与路由重建（`pkg/config` + `pkg/llm` + `app`）

1. **`pkg/config/config.go` & `pkg/config/connection_profiles.go` & `pkg/config/routing.go`**：
   - `ConnectionProfile` 新增：
     - `ProviderID string`（厂商 ID，如 `openai` / `anthropic` / `gemini` / `deepseek` / `openrouter` / `siliconflow` / `dashscope` / `zhipu` / `moonshot` / `volcengine` / `ollama` / `ccr` / `custom`）
     - `ImportedModels []string`（已导入并保存的模型清单，去重，上限 200 条）
   - `Config` 新增：
     - `PrimaryModel string`（主路选用模型；为空时回退主连接默认 `Model`）
     - `SecondaryModel string`（辅路选用模型；为空时回退辅连接默认 `Model`）
     - `FallbackModel string`（备用路选用模型；为空时回退备用连接默认 `Model`）
   - `NormalizeImportedModels(models []string, defaultModel string) []string`：清洗、去重并保持默认模型可见；若 `profile.Model == ""` 且 `ImportedModels` 非空，自动以首项补齐 `profile.Model`。
   - `ApplyProfileToActiveConnection(cfg, profile)`：若 `cfg.ActiveConnectionProfileID == profile.ID` 且 `cfg.PrimaryModel != ""`，将 `cfg.Model` 设为 `cfg.PrimaryModel`，避免编辑 API 密钥或重新导入模型时覆盖用户在「模式编排」选定的主模型。
   - `DeleteConnectionProfile(cfg, id)`：删除被辅/备引用的 API 时，同时清空对应的 `SecondaryModel` / `FallbackModel`。
2. **`pkg/llm/router.go`**：
   - `buildRouteCandidate(cfg, profileID, modelOverride, lane)` 支持覆盖模型名；
   - 去重键改为 `routeCandidateKey(profileID, model)`，允许**同一 API 接口配置不同模型**进行 `race` / `hedged` / `fallback`；
   - `countConfiguredRoutingLanes(cfg)`（`app/routing.go`）同步使用 `(ProfileID, Model)` 去重。
3. **`app/connection_profiles.go` & `app/routing.go`**：
   - `ConnectionProfileSummary` 新增 `ProviderID string`、`Models []string`；
   - `ConnectionProfileDraft` 新增 `ProviderID string`、`Models []string`、`Activate *bool`；
   - `SaveConnectionSettings`：当 `Activate != nil && !*Activate` 且仓库已有正式连接时，仅入库更新/新增该 API（若正在编辑的就是当前主连接，则同步刷新其凭据/地址但保留 `PrimaryModel`），**不强行抢占主模型**；若仓库此前为空（或来自 `legacy-current`），仍自动设为首条主连接。
   - 新增 `SaveOrchestrationSettings(req OrchestrationDraft) SaveOrchestrationResult`：独立保存主/辅/备 `(ProfileID, Model)`、四种模式及对冲/超时参数，立即刷新 `llmService` 路由器与前端状态。
   - `UpdateFromJSON` 同步支持 `primaryModel`、`secondaryModel`、`fallbackModel` 与 `primaryConnectionProfileId`（可选）。

## 2. 前端双子界面整体重建（`frontend/src`）

1. **厂商目录配置 `frontend/src/utils/api-providers.js`**（新增）：
   - 统一维护主流厂商目录（OpenAI、Anthropic Claude、Google Gemini、DeepSeek、OpenRouter、硅基流动 SiliconFlow、阿里百炼、智谱 GLM、Moonshot Kimi、火山方舟、Ollama 本地、CCR 本地网关、自定义 OpenAI 兼容、自定义请求模板），含默认 BaseURL、原生协议、默认 EndpointPath 与展示图标/标签。
2. **顶部紧凑「已保存 API」卡片栏 `frontend/src/components/ConnectionProfileManager.vue`**（整体重构）：
   - 移除旧版笨重的「已配置连接」下拉框和活动状态绑定；
   - 改为紧凑横向可换行的「已保存 API」卡片条 + 醒目的 `+ 新建 API` 按钮：每张卡片展示厂商/名称、主机地址、已导入模型数量（如 `12 模型`）与 Key 状态，点击卡片即可加载到下方表单编辑，内置内联二次确认删除（仍禁用 `confirm()`，受保护主连接给出清晰提示）。
3. **「创建 API」表单 `frontend/src/components/ProviderSelect.vue` + `SettingsModal.vue`**（整体重构）：
   - **第一步：自选厂商**（前置平铺厂商芯片，点击自动填充名称、推荐地址与协议，绝不自动发起网络请求）；
   - **第二步：连接名称 + 接口地址 + API Key**（原生支持 `openai_chat`、`anthropic_messages`、`openai_responses`、`custom_json` 四种协议，不再强行把原生 Claude/Responses 降级为非流式自定义模板）；
   - **第三步：导入并保存接口模型**：点击「导入接口模型」拉取目录，展示可搜索的多选模型列表（支持一键全选/清空、按需勾选要保存的模型、手动输入追加自定义模型、单条移除已保存模型）；底部「保存 API 到仓库」+「测试连接」。
4. **「模式编排」面板 `frontend/src/components/ModelRoutingPanel.vue`**（整体重构）：
   - **主模型 / 辅模型 / 备用模型**三张清晰通道卡片，每张卡片内置 **二级联动**：
     - 第 1 列：选择已保存的 API 接口；
     - 第 2 列：从该 API 已保存的模型列表中选择具体模型（支持搜索/手动输入覆盖，切换 API 时自动带出该接口首个模型）。
   - 支持**同一 API 接口选不同模型**（如主路 `OpenRouter / gpt-5.4` + 辅路 `OpenRouter / claude-3.7-sonnet`），只有当「API + 模型」完全相同时才提示去重。
   - **四种模式控制**（仅主模型 / 主备回退 / 智能对冲 / 双路竞速）+ 延迟/超时微调 + **快捷键轮换控制条** + 独立的「保存模式编排」按钮。
5. **状态管理 `frontend/src/stores/settings.js` & `frontend/src/services/api.js`**：
   - 将「API 仓库编辑草稿（`apiDraft` / `tempSettings`）」与「模式编排草稿（`orchestration`）」彻底解耦，互不串扰；
   - 「保存 API」调用 `saveConnectionSettings({ ..., activate: false })`；
   - 「保存模式编排」与「保存全部设置」分别干净落盘。

## 3. 回归测试同步策略

- 更新 `frontend/connection_profiles_regression_test.mjs`、`frontend/ccr_ui_regression_test.mjs`、`frontend/unified_api_settings_regression_test.mjs`、`frontend/model_connectivity_regression_test.mjs`、`frontend/model_routing_regression_test.mjs`，使其既继续守住所有安全与并发不变量（无密钥泄露、无自动联网、无 `confirm()`、迟到请求丢弃），又准确反映 Change 048 重建后的双子界面与原生协议架构。
