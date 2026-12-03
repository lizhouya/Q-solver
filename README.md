<div align="center">
  <img src="assets/banner.jpg" alt="Q-Solver Plus Banner" width="100%">

  <h1>Q-Solver Plus</h1>
  <p><strong>AI 桌面解题与笔试题库归档助手 —— 截图即提问，多端同步，自动沉淀题库。</strong></p>
  <p>基于 <a href="https://github.com/jym66/Q-solver">jym66/Q-solver</a> 深度二次开发，在原版隐藏悬浮解题的基础上，新增<strong>笔试题库归档与导出 Skills</strong>、<strong>手机/平板实时同步输出</strong>、<strong>20 套加密 API 连接档案</strong>以及<strong>双语/多模型实战增强</strong>。</p>

  <p>
    <a href="https://github.com/lizhouya/Q-solver/stargazers"><img src="https://img.shields.io/github/stars/lizhouya/Q-solver?color=ffcb6b&style=for-the-badge&labelColor=30363d" alt="Stars"></a>
    <a href="https://github.com/lizhouya/Q-solver/releases"><img src="https://img.shields.io/github/v/release/lizhouya/Q-solver?include_prereleases&color=89d185&style=for-the-badge&labelColor=30363d" alt="Release"></a>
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
> **Fork 来源与致谢**：本项目 **Q-Solver Plus**（[lizhouya/Q-solver](https://github.com/lizhouya/Q-solver)）Fork 自开源项目 **[jym66/Q-solver](https://github.com/jym66/Q-solver)**，感谢原作者 [@jym66](https://github.com/jym66) 打造的优秀基础架构。本项目完整保留上游 **CC BY-NC 4.0** 许可协议，仅供非商业个人学习与研究使用。

---

## Q-Solver Plus 相对原版的核心增强

在继承原版「截图即问、隐身模式、悬浮不抢焦点、鼠标穿透」的基础上，**Q-Solver Plus** 围绕高频笔试与复盘场景进行了全面升级：

| 模块 | 新增 / 增强能力 |
| :--- | :--- |
| **笔试题库归档与导出** | 自动分段记录、题库详情弹窗、轮次编辑、截图灯箱、分段元数据编辑、持久化空段、断点续接历史分段、**原稿 / 模型结构化整理**双模式导出，并内置题库导出 Skills |
| **手机 / 平板多端同步** | 局域网固定 Token 同步页（SSE 实时推送），支持桌面/手机/双端输出模式切换、桌面自动隐藏、全局快捷键远程滚动手机答案与一键清屏 |
| **统一 API 连接档案** | 支持 `OpenAI 兼容 Chat Completions` 与 `自定义 JSON 请求模板` 双模式，加密保存最多 **20 条完整连接档案**，支持本地无鉴权接口与自定义 Headers |
| **实战解题体验升级** | 原图重试（网络中断无需重截）、真实中断请求、快速解题（`gen-speed` 临时提速）、中英双语对照排版、分段题型记忆、多模型协同调度 |
| **高效答案复制** | 桌面端与同步端均支持「仅复制可填写答案」与「复制题号+答案」，自动识别单选、多选与多空题 |

---

## 五张图看懂界面与工作流

### 1. 欢迎页与运行状态：打开即知配置是否就绪

<img src="assets/img1.png" alt="Q-Solver Plus 欢迎页与运行状态" width="100%">

- 首页直接展示核心快捷键与实时状态（API Key、Base URL、当前模型、隐藏模式）
- 适合作为常驻桌面的轻量级 AI 解题与复盘助手

### 2. 截图设置：在清晰度与速度之间自由权衡

<img src="assets/img2.png" alt="Q-Solver Plus 截图设置" width="100%">

- 支持区域截图与全屏截图，单轮支持 1～3 张截图联合提问
- 可配置原图上传、压缩质量、锐化与灰度模式，按题型控制 Token 成本

### 3. 模型与场景：同一模型切换不同解题风格

<img src="assets/img3.png" alt="Q-Solver Plus 模型与场景" width="100%">

- 独立场景管理页，针对算法题、笔试客观题、面试题、代码报错快速切换 Prompt 风格
- 支持“快速解题”快捷键临时切换提速场景，不改写默认持久配置

### 4. 统一 API 与连接档案：官方、中转与本地模型一站接入

<img src="assets/img4.png" alt="Q-Solver Plus 模型与 API 配置" width="100%">

- 提供 `OpenAI 兼容 Chat Completions` 与 `自定义 JSON 请求模板` 两种模式
- 支持本地无鉴权接口、自定义 Headers 与最多 **20 条加密连接档案**一键切换草稿
- 内置“刷新候选模型”与“测试 API 连接”诊断能力

### 5. 结果页与题库复盘：适合连续做题、追问与归档

<img src="assets/img5.png" alt="Q-Solver Plus 结果页" width="100%">

- 左侧历史列表支持回看、轮次编辑与截图灯箱预览
- 右侧结构化输出思路、公式、代码与文末答案汇总，一键导出到本地题库目录

---

## 核心功能一览

- **桌面浮窗与低打扰**：隐身模式（防多数录屏/共享）、悬浮不抢焦点、鼠标穿透、全局快捷键微调位置。
- **笔试题库全流程**：
  - 在「设置 → 题库」指定本地题库目录后，首题自动懒创建分段，支持「开始下一套（`Ctrl + Shift + N`）」无缝切段；
  - 导出时可按需开启模型整理（自动生成待核对题目、参考答案、知识点与解析）或纯本地导出 `原始记录.md` + `assets/`；
  - 支持最多 20 个近期分段可视化管理、详情查看、元数据编辑与断点续接。
- **移动端实时同步**：在「设置 → 输出」查看局域网固定同步链接，手机/平板扫码或打开浏览器即可实时查看解题流，并由电脑端快捷键远程控制滚动与清屏。
- **简历解析**：支持导入 PDF 简历并调用自定义模型整理为结构化 Markdown。

---

## 快速开始

### 方式一：下载预编译版本

前往 [Releases 页面](https://github.com/lizhouya/Q-solver/releases) 下载 Windows x64 预编译包（附 `SHA256SUMS`）。升级前请正常退出旧版本并备份个人配置与题库目录。

> [!NOTE]
> 如需获取上游原版发行包，请前往原仓库 [jym66/Q-solver Releases](https://github.com/jym66/Q-solver/releases)。

### 方式二：源码构建运行

环境要求：**Go 1.25+**、**Node.js 22+**、**Wails CLI v2**。

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest

git clone https://github.com/lizhouya/Q-solver.git
cd Q-solver
npm --prefix frontend ci

# 开发模式运行
wails dev

# 构建生产发布版
wails build -ldflags "-s -w" -tags prod
```

---

## 默认快捷键

| 动作 | Windows | macOS |
| :--- | :---: | :---: |
| 截图 | `F8` | `Cmd + 1` |
| 发送解题 | `Ctrl + J` | `Cmd + J` |
| 快速解题 | `Ctrl + Shift + J` | `Cmd + Shift + J` |
| 中断解题 | `Ctrl + Shift + X` | `Cmd + Shift + X` |
| 隐身模式（防录屏） | `F9` | `Cmd + 2` |
| 隐藏 / 显示窗口 | `Ctrl + Shift + H` | `Cmd + 4` |
| 鼠标穿透 | `F10` | `Cmd + 3` |
| 微调窗口位置 | `Alt + 方向键` | `Cmd + Option + 方向键` |
| 滚动内容（支持同步端路由） | `Alt + PgUp / PgDn` | `Cmd + Option + Shift + 方向键` |
| 清空同步端显示 | `Shift + C` | — |
| 开始下一套笔试 | `Ctrl + Shift + N` | — |

> Windows 支持在「设置 → 常规」中自定义录制全部快捷键；macOS 当前使用默认固定快捷键。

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
