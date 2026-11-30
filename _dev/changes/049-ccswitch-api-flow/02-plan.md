# Change 049 — 实施方案

1. **升级厂商目录 [`frontend/src/utils/api-providers.js`](../../../frontend/src/utils/api-providers.js)**：
   - 补充分组分类：`model`（模型厂商）、`aggregator`（第三方平台）、`local`（本地服务）、`custom`（自定义配置）；
   - 为每个供应商补充 `domain`（展示域名）、`shortCode` 与 `color`（统一品牌徽标）、`description` 及 `recommendedModels`（便于用户未拉目录前参考），并新增常用厂商（MiniMax、StepFun 阶跃星辰、百度千帆、腾讯云混元等 OpenAI 兼容预设）。
2. **构建 CC-Switch 风格三段视图**：
   - **视图 A（`list`）—— 重构 [`ConnectionProfileManager.vue`](../../../frontend/src/components/ConnectionProfileManager.vue)**：
     - 展示已保存供应商卡片（品牌徽标 + 名称 + 域名 + 已导入模型数 + Key 状态 + `主/辅/备`角标 + 独立「编辑」「删除」按钮 + 内联二次确认删除）；
     - 顶部突出 **`+ 添加供应商`** 按钮，底部提示「添加完 API 后，切换到上方「模式编排」分配主/辅/备模型」。
   - **视图 B（`pick-vendor`）—— 新建 [`ApiVendorPicker.vue`](../../../frontend/src/components/ApiVendorPicker.vue)**：
     - 顶部 `< 返回` + `添加供应商`；
     - 搜索框（按名称、域名、ID 实时过滤）；
     - 左侧分类计数栏（全部 / 模型厂商 / 第三方平台 / 本地服务 / 自定义）+ 右侧置顶「自定义配置」卡片与两列供应商卡片网格；点选卡片触发 `select-vendor`。
   - **视图 C（`form`）—— 重构 [`ProviderSelect.vue`](../../../frontend/src/components/ProviderSelect.vue) + [`SettingsModal.vue`](../../../frontend/src/components/SettingsModal.vue)**：
     - 顶部 `< 返回` + 标题（`添加供应商` / `编辑供应商`）+ 已选厂商横幅（品牌徽标、名称、域名、右侧 **`更换`** 按钮）；
     - 表单字段顺序对齐 CC-Switch：名称、接口格式（原生四协议）、API Key、Base URL、折叠高级设置；
     - **模型配置区**：左侧「模型配置（N）」，右侧紧贴 **`↓ 获取模型列表`**（支持刷新候选模型与搜索多选）与 **`+ 手动添加`** 按钮，下方清晰展示每条模型 ID 行（可设为默认测试模型、单条删除），并保留 `<ModelSelect>` 手动输入/搜索和文字/图片实测；
     - 表单底部固定清晰操作栏：**`测试 API 连接`** + **`取消`** + **`添加`**（新建态）/ **`保存修改`**（编辑态）；保存成功后自动回到视图 A，并在「添加/编辑」子视图期间隐藏模态框底部全局「保存全部设置」避免误点。
3. **优化 `settings.js` 的厂商切换命名逻辑**：
   - 在新建态（`selectedConnectionProfileID === ''`）选择供应商时，自动将 `connectionProfileName` 填为该厂商名（若未手动自定义过），不再保留旧连接名称，从根源避免误覆盖与命名错乱。
4. **同步前端回归测试并全量验证**：
   - 更新受影响的前端测试（重点检验三步视图、搜索/分类选厂商、新建自动命名不覆盖旧连接、`获取模型列表` / `+ 手动添加` 按钮、无 `confirm()`、窄窗防溢出），运行全量 Go/Node/Vite 检查并产出 `Q-Solver-candidate-change049.exe`。
