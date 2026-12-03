<div align="center">
  <img src="assets/banner.jpg" alt="Q-Solver Plus Banner" width="100%">

  <h1>Q-Solver Plus</h1>
  <p><strong>AI 桌面解题与笔试题库归档助手 —— 截图即提问，多模型编排，多端同步，自动沉淀题库。</strong></p>
  <p>基于 <a href="https://github.com/jym66/Q-solver">jym66/Q-solver</a> 深度二次开发，在原版隐身悬浮解题基础上，全面升级<strong>主辅双路 + 备用兜底模型编排</strong>、<strong>双语分栏与笔试题库工作流</strong>、<strong>手机/平板实时同步</strong>以及<strong>全键盘快捷键录制</strong>。</p>

  <p>
    <a href="https://github.com/Dabuguo9jiaru/Q-solver-plus/stargazers"><img src="https://img.shields.io/github/stars/Dabuguo9jiaru/Q-solver-plus?color=ffcb6b&style=for-the-badge&labelColor=30363d" alt="Stars"></a>
    <a href="https://github.com/Dabuguo9jiaru/Q-solver-plus/releases"><img src="https://img.shields.io/github/v/release/Dabuguo9jiaru/Q-solver-plus?include_prereleases&color=89d185&style=for-the-badge&labelColor=30363d" alt="Release"></a>
    <a href="https://github.com/jym66/Q-solver"><img src="https://img.shields.io/badge/Forked%20from-jym66%2FQ--solver-58a6ff?style=for-the-badge&labelColor=30363d" alt="Forked from jym66/Q-solver"></a>
    <img src="https://img.shields.io/badge/Go-1.25+-00ADD8?style=for-the-badge&logo=go&logoColor=white&labelColor=30363d" alt="Go">
    <img src="https://img.shields.io/badge/Vue-3.x-4FC08D?style=for-the-badge&logo=vue.js&logoColor=white&labelColor=30363d" alt="Vue">
    <img src="https://img.shields.io/badge/Wails-v2-E30613?style=for-the-badge&logo=wails&logoColor=white&labelColor=30363d" alt="Wails">
  </p>

  <p>
    <img src="https://img.shields.io/badge/Windows-0078D6?style=flat-square&logo=windows&logoColor=white" alt="Windows">
    <img src="https://img.shields.io/badge/macOS-000000?style=flat-square&logo=apple&logoColor=white" alt="macOS">
    <img src="https://img.shields.io/badge/License-CC%20BY--NC%204.0-lightgrey?style=flat-square" alt="CC BY-NC 4.0">
  </p>

  <p>
    <a href="README_EN.md">English</a>
  </p>
</div>

---

> [!IMPORTANT]
> **Fork 来源与致谢**：本项目 **Q-Solver Plus**（[Dabuguo9jiaru/Q-solver-plus](https://github.com/Dabuguo9jiaru/Q-solver-plus)）Fork 自开源项目 **[jym66/Q-solver](https://github.com/jym66/Q-solver)**，感谢原作者 [@jym66](https://github.com/jym66) 打造的优秀基础架构。本项目完整保留上游 **CC BY-NC 4.0** 许可协议，仅供非商业个人学习与研究使用。

---

## Q-Solver Plus 相对原版的核心增强

| 模块 | 新增 / 增强能力 |
| :--- | :--- |
| **多模型三通道编排** | 支持 **主路（Lane 1）+ 辅路（Lane 2）+ 备用兜底（Fallback）** 两级槽位编排，支持 `Ctrl+Shift+M` 随时切换编排模式（如主备回退） |
| **双语分栏与题库工作流** | 正文支持 `EN / 中文` 双语对照卡片；自动按分段记录题库，支持**题型记忆**、历史轮次管理、元数据编辑、详情弹窗、截图灯箱、**导出题库 Skills** 与一键「开始下一套」 |
| **统一 API 供应商管理** | 最多加密保存 **20 组 API 供应商配置**，兼容官方直连、OpenAI 兼容接口、本地网关（如 CCR）与自定义 JSON 模板 |
| **手机 / 平板多端同步** | 支持 `desktop`（仅电脑）/ `mobile`（仅手机，电脑隐藏答案）/ `dual`（双端同步）三种输出模式，局域网固定 Token 实时推送，电脑端一键清屏与远程滚动 |
| **全键盘低打扰体验** | 全套全局快捷键支持在设置页直接**点击录制**；支持隐身模式、鼠标穿透、悬浮不抢焦点、原图重试、真实中断与快速解题 |

---

## 七张实机界面看懂 Q-Solver Plus

### 1. 主界面与顶部悬浮工具栏：极简常驻，一键直达

<img src="assets/ui-welcome.png" alt="Q-Solver Plus 主界面与欢迎页" width="100%">

- 顶部胶囊工具栏集成 `截图解题`、当前编排模式徽标（如 `主备回退`）、快捷键胶囊、运行状态指示点、`题库 · 本段提交计数` 以及深色模式切换
- 主界面清晰提示核心快捷键，适合常驻桌面边缘低打扰运行

### 2. 实战解题与题库分段：双语分栏 + 题型记忆 + 一键归档

<img src="assets/ui-solving-result.png" alt="Q-Solver Plus 双语对照与题库分段界面" width="100%">

- **左侧历史栏**：按轮次记录当前分段全部提交，支持随时回看与单条清理
- **题库分段条**：实时显示当前 `题型记忆`、`后台当前分段` 与提交次数，提供 `编辑信息`、`导出题库`、`结束本段`、`开始下一套` 完整闭环操作
- **结构化双语阅读**：英语/双语场景自动以 `EN / 中文` 对照卡片清晰排版，方便速览与复盘

### 3. 运行状态悬浮面板：连接、模式与同步端一目了然

<img src="assets/ui-runtime-status.png" alt="Q-Solver Plus 运行状态悬浮面板" width="100%">

- 点击顶栏状态点即时查看 `API Key`、`Base URL`、当前模型、编排模式（`Ctrl+Shift+M` 快切）、`隐身模式` 与 `同步端` 状态
- 底部内置 `清空同步端显示` 快捷按钮，随时重置手机/平板展示区

### 4. 多供应商 API 管理：官方直连与本地网关统一托管

<img src="assets/ui-api-providers.png" alt="Q-Solver Plus API 供应商管理" width="100%">

- 支持保存最多 **20 组加密 API 供应商配置**，密钥全程加密托管、界面仅显示 `Key 已填`
- 支持为同一网关导入多个模型并打上 `主模型`、`辅模型`、`备用` 角色标签；窗口顶部提示关闭设置后自动恢复低打扰模式

### 5. 模型模式编排：主辅双路 + 备用兜底

<img src="assets/ui-model-orchestration.png" alt="Q-Solver Plus 模型模式编排" width="100%">

- 每个槽位按「**API 接口 → 具体模型**」两级自由组合，同一个多模型网关（如 OpenRouter / CCR）可直接为不同通道分配不同模型
- 独立配置 **主路（Lane 1）**、**辅路（Lane 2）** 与 **兜底（Fallback）**，主接口超时或异常时平滑回退，保障关键场景不断流

### 6. 多端同步输出：桌面 / 手机 / 双端自由切换

<img src="assets/ui-display-mobile-sync.png" alt="Q-Solver Plus 多端输出与手机局域网同步" width="100%">

- 支持 `desktop`（仅电脑）、`mobile`（仅手机，电脑端隐藏答案）、`dual`（双端同时显示）三种输出模式
- 支持局域网**固定同步链接**（重启后无需反复扫码）与一键复制，配合电脑端快捷键实现远程滚动与一键清屏

### 7. 全套可录制全局快捷键：全流程免鼠标操作

<img src="assets/ui-hotkeys-settings.png" alt="Q-Solver Plus 全局快捷键录制" width="100%">

- 覆盖截图、发送解题、快速解题、中断解题、删除截图、隐身模式、隐藏/显示窗口、鼠标穿透、微调位置、内容滚动、清空同步端与开始下一套
- Windows 支持在「设置 → 常规」中直接**点击录制**自定义组合键

---

## 快速开始

### 方式一：下载预编译版本

前往 [Releases 页面](https://github.com/Dabuguo9jiaru/Q-solver-plus/releases) 下载 Windows x64 预编译包（附 `SHA256SUMS`）。升级前请正常退出旧版本并备份个人配置与题库目录。

> [!NOTE]
> 如需获取上游原版发行包，请前往原仓库 [jym66/Q-solver Releases](https://github.com/jym66/Q-solver/releases)。

### 方式二：源码构建运行

环境要求：**Go 1.25+**、**Node.js 22+**、**Wails CLI v2**。

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest

git clone https://github.com/Dabuguo9jiaru/Q-solver-plus.git
cd Q-solver-plus
npm --prefix frontend ci

# 开发模式运行
wails dev

# 构建生产发布版
wails build -ldflags "-s -w" -tags prod
```

---

## 技术栈

- **Core**：Go 1.25+
- **Desktop Framework**：Wails v2
- **Frontend**：Vue 3 + Pinia
- **LLM Access**：OpenAI-compatible Chat API & Safe JSON Request Template

---

## License 与来源声明

- 本项目基于 **[jym66/Q-solver](https://github.com/jym66/Q-solver)**（原作者 [@jym66](https://github.com/jym66)）进行二次开发与功能扩展。
- 依照原仓库许可条款，本项目继续采用 **CC BY-NC 4.0（知识共享 署名-非商业性使用 4.0 国际许可协议）** 开源，仅供个人学习与研究使用，禁止用于商业用途。
