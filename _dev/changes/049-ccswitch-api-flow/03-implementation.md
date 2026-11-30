# Change 049 — 实现过程记录

实施日期：2026-11-29  
所在分支：`dev/qsolver-custom`

## 1. 供应商目录升级

- 更新 [`frontend/src/utils/api-providers.js`](../../../frontend/src/utils/api-providers.js)：
  - 扩充至 18 个供应商与自定义预设，划分为 `全部` / `模型厂商` / `第三方平台` / `本地服务` / `自定义`；
  - 为每项补齐品牌短码与配色（`shortCode` / `color`）、展示域名（`domain`）与常用模型快捷推荐（`recommendedModels`）。

## 2. CC-Switch 风格三步引导交互重构

- **视图 1（已保存 API 列表）** — 重构 [`frontend/src/components/ConnectionProfileManager.vue`](../../../frontend/src/components/ConnectionProfileManager.vue)：
  - 展示每条已保存 API 的品牌徽标、名称、域名、模型数量、前 3 个已保存模型标签预览、`主模型/辅模型/备用`角标，以及明确的 **`编辑`** / **`删除`** 按钮和醒目 **`+ 添加供应商`** 主按钮；底部附「前往模式编排 →」直达引导。
- **视图 2（搜索与分类选择供应商）** — 新建 [`frontend/src/components/ApiVendorPicker.vue`](../../../frontend/src/components/ApiVendorPicker.vue)：
  - 顶部 `< 返回` + `添加供应商`，下方实时搜索框（名称/网址/ID），左侧分类计数栏 + 右侧置顶自定义卡片与两列供应商卡片，点选卡片直接进入表单并预填默认配置，绝不自动联网。
- **视图 3（单供应商配置表单）** — 重构 [`frontend/src/components/ProviderSelect.vue`](../../../frontend/src/components/ProviderSelect.vue) 与 [`frontend/src/components/SettingsModal.vue`](../../../frontend/src/components/SettingsModal.vue)：
  - 顶部 `< 返回` + 标题（`添加供应商` / `编辑供应商`）+ 已选厂商横幅（带 **`更换`** 按钮）；
  - 表单顺序对齐 CC-Switch：名称、接口格式（原生四协议）、API Key、Base URL、折叠高级设置；
  - **模型配置区**：标题行右侧直接放置 **`↓ 获取模型列表`** 与 **`+ 手动添加`** 按钮，附厂商快捷推荐模型芯片、可搜索的多选复选框目录与表格化已加入模型列表（支持设为测试模型 / 单条移除）；
  - 表单底部提供清晰操作栏（`添加供应商（保存 API 设置）` / `保存修改（入库）` + `测试 API 连接` + `取消`），保存成功自动返回列表视图；进入添加/编辑态时自动隐藏模态框底部全局「保存全部设置」，彻底消除双保存按钮混淆。
- 更新 [`frontend/src/stores/settings.js`](../../../frontend/src/stores/settings.js)：新建供应商选择厂商预设时自动填入厂商名称，杜绝沿用旧连接名称误覆盖。
- 同步更新 `ccr_ui_regression_test.mjs`、`connection_profiles_regression_test.mjs`、`model_routing_regression_test.mjs`。
