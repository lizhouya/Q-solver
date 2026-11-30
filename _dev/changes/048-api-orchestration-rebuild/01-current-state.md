# Change 048 — 现状快照（动手前）

记录时间：2026-11-29  
所在分支：`dev/qsolver-custom`（工作区包含未提交的 Change 044～047 预期改动）

## 1. 当前架构痛点

- `pkg/config/config.go`：`ConnectionProfile` 仅保存单个 `Model string`，无法在同一接口下持久化已导入的多个模型。
- `pkg/llm/router.go`：路由通道去重键仅为 `ProfileID`，导致同一中转站/聚合接口（如 OpenRouter、CCR）无法选出两个不同模型参与双路竞速或智能对冲。
- `app/connection_profiles.go`：`SaveConnectionSettings` 每次保存都会调用 `ApplyProfileToActiveConnection`，强行把刚创建的 API 设为当前主模型，且返回的 `ConnectionProfileSummary` 不含该接口已导入的模型清单。
- `frontend/src/components/SettingsModal.vue` + `ConnectionProfileManager.vue` + `ProviderSelect.vue`：
  - 顶部保留旧版「已配置连接」下拉框（含「活动」状态）+ 浏览器原生样式的「新建连接」按钮；
  - 厂商预设隐藏在 `<details>高级设置</details>` 中，且协议仅暴露 `openai_chat` 和 `custom_json`，旧 `migrateLegacyConnectionDraft` 会把原生 `anthropic_messages` / `openai_responses` 强转为非流式模板；
  - 「模式编排」仅能按连接选槽位，无法选该连接下的具体模型。
