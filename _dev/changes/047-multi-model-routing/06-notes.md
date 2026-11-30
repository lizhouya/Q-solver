# Change 047 — 总结与注意事项

## 1. 核心交付

- **前端双子界面**（「设置 → 模型与 API」）：
  1. **「创建 API」**：输入接口地址、API Key、协议模式或快捷厂商预设（OpenAI / DeepSeek / OpenRouter / 硅基流动 / Gemini 兼容 / Ollama / CCR），导入接口模型列表、测试连接并保存为连接记录；
  2. **「模式编排」**：从已保存连接中分配**主模型（主路）+ 辅模型（辅路）+ 备用模型（兜底）**，支持实时链路预览、**四种模式控制**（`仅主模型` / `主备回退` / `智能对冲` / `双路竞速`）、对冲延迟与首字超时参数调节，以及快捷键轮换控制。
- **Go 原生多模型路由引擎**：零新增第三方依赖实现 Winner-Takes-All 流式缓冲与即时败者取消、429/401/403/5xx/超时/空响应自动回退、用户取消零回退、重复连接去重与脱敏切换通知。
- **全局快捷键模式轮换**：默认 `Ctrl+Shift+M`（Windows）/ `⌘⇧M`（macOS），可在「设置 → 常规」自定义录制，按键即时持久化并同步顶部栏胶囊与 Toast。

## 2. 踩坑与契约保护

- 既有 `ccr_ui_regression_test.mjs` 要求 `SettingsModal.vue` 保留「刷新候选模型」字样，已采用「导入 / 刷新候选模型」同时满足新交互语义与旧回归断言。
- 既有 `model_layout_regression_test.mjs` 要求 `<ModelSelect>` 精确保留 `:active="ui.showSettings && ui.activeTab === 'api'"` 表达式，已保持不变并在切换子界面时重置 `modelDropdownOpen`。

## 3. 当前状态与遗留项

- 本次实现与自动化验证、候选版构建均已完成；真实 GUI 实机与多厂商 API 实测状态为 `NEEDS_USER`，Windows `go test -race` 状态为 `BLOCKED`。
- 工作区目前存在预期未提交修改（含 Change 044 / 045 / 046 / 047）；未获用户明确授权前不执行提交、推送、发布或稳定版晋升，本 Change 暂不 Close。
