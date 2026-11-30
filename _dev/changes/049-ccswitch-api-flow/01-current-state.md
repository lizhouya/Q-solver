# Change 049 — 现状快照（动手前）

记录时间：2026-11-29  
所在分支：`dev/qsolver-custom`（工作区含未提交的 Change 044～048 预期改动）

- `frontend/src/components/SettingsModal.vue`：「创建 API」子界面当前将 `ConnectionProfileManager`、`ProviderSelect` 与 `connection-workspace` 垂直平铺在同一滚动容器内；默认处于选中已有连接状态，直接点击厂商芯片会修改当前已选连接草稿，且「导入 / 刷新候选模型」与「保存 API 设置（入库）」位于表单最下方，容易被底部全局「保存全部设置」误导。
- `frontend/src/utils/api-providers.js`：当前为扁平 14 项厂商数组，缺少 CC-Switch 风格的分类（`model` / `aggregator` / `local` / `custom`）、域名副标题、图标配色及推荐默认模型提示。
- 后端 `pkg/config`、`pkg/llm`、`app` 已在 Change 048 完成多模型仓库（`ProviderID`、`ImportedModels`、`activate: false`、`SaveOrchestrationSettings`）全部能力，本 Change 无需修改后端业务代码。
