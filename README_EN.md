<div align="center">
  <img src="assets/banner.jpg" alt="Q-Solver Plus Banner" width="100%">

  <h1>Q-Solver Plus</h1>
  <p><strong>AI Desktop Problem-Solving &amp; Question-Bank Archive Assistant.</strong></p>
  <p>An enhanced fork of <a href="https://github.com/jym66/Q-solver">jym66/Q-solver</a> featuring multi-model orchestration (Primary + Secondary + Fallback), bilingual solving cards, full question-bank archiving &amp; export skills, mobile/tablet real-time sync, and recordable global hotkeys.</p>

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
    <a href="README.md">中文</a>
  </p>
</div>

---

> [!IMPORTANT]
> **Upstream Attribution**: **Q-Solver Plus** ([Dabuguo9jiaru/Q-solver-plus](https://github.com/Dabuguo9jiaru/Q-solver-plus)) is forked from **[jym66/Q-solver](https://github.com/jym66/Q-solver)** by [@jym66](https://github.com/jym66). It retains the original **CC BY-NC 4.0** non-commercial license for personal learning and research only.

---

## Key Enhancements Over Upstream

- **3-Lane Model Orchestration**: Configure **Primary (Lane 1) + Secondary (Lane 2) + Fallback** across up to 20 encrypted API providers (official APIs, OpenAI-compatible gateways, local CCR gateways, or custom JSON templates), switchable on the fly via `Ctrl+Shift+M`.
- **Question-Bank Archive & Bilingual Layout**: Side-by-side `EN / 中文` cards, per-segment question-type memory, round history, metadata editing, export skills, and one-click "Start Next Set".
- **Mobile / Tablet Real-Time Sync**: Switch between `desktop`, `mobile` (hide desktop answer), and `dual` output modes over LAN with fixed token links and remote scroll/clear hotkeys.
- **Recordable Global Hotkeys**: Click-to-record hotkeys on Windows for capture, solve, fast solve, cancel, stealth mode, click-through, window nudging, and sync screen clearing.

---

## UI Overview

### 1. Main Window & Floating Capsule Toolbar
<img src="assets/ui-welcome.png" alt="Q-Solver Plus Main Window" width="100%">

### 2. Bilingual Solving View & Question-Bank Segment Bar
<img src="assets/ui-solving-result.png" alt="Q-Solver Plus Bilingual Solving & Question Bank" width="100%">

### 3. Live Runtime Status Popover
<img src="assets/ui-runtime-status.png" alt="Q-Solver Plus Runtime Status" width="100%">

### 4. Multi-Provider API Management (Up to 20 Encrypted Profiles)
<img src="assets/ui-api-providers.png" alt="Q-Solver Plus API Providers" width="100%">

### 5. Multi-Model Orchestration (Lane 1 + Lane 2 + Fallback)
<img src="assets/ui-model-orchestration.png" alt="Q-Solver Plus Model Orchestration" width="100%">

### 6. Multi-Device Output & Mobile LAN Sync
<img src="assets/ui-display-mobile-sync.png" alt="Q-Solver Plus Mobile LAN Sync" width="100%">

### 7. Click-to-Record Global Hotkeys
<img src="assets/ui-hotkeys-settings.png" alt="Q-Solver Plus Global Hotkeys" width="100%">

---

## Quick Start

### Download Prebuilt Release
Grab the latest Windows x64 build from [Releases](https://github.com/Dabuguo9jiaru/Q-solver-plus/releases). For upstream releases, see [jym66/Q-solver Releases](https://github.com/jym66/Q-solver/releases).

### Build from Source
Requirements: **Go 1.25+**, **Node.js 22+**, **Wails CLI v2**.

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest

git clone https://github.com/Dabuguo9jiaru/Q-solver-plus.git
cd Q-solver-plus
npm --prefix frontend ci

wails dev
# Production build:
wails build -ldflags "-s -w" -tags prod
```

---

## License

Licensed under **CC BY-NC 4.0** (inherited from [jym66/Q-solver](https://github.com/jym66/Q-solver)), for non-commercial personal study and research only.
