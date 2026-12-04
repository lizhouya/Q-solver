# 总结与注意事项 — 06

## 关键成果
- 以零新增 Go 依赖、纯 Go 零 CGO 架构落地 Q-Solver 本地 RAG 知识库，开箱即用（本地 Windows WinRT 离线 OCR + 本地 BM25），并支持可选 VLM 提词回退与 OpenAI 兼容 Embedding RRF 混合检索。
- 严格隔离配置与密钥边界：`<UserConfigDir>/Q-Solver/rag-settings.json` 与 `rag-index/` 独立存放，永不落盘明文 API Key。
- 严格保护解题核心体验：RAG 片段仅进入发送侧当前轮，不污染 `KeepContext` 历史与 Mobile 协议；Fast 模式具备 1200ms 硬超时降级。

## 遗留项与交付状态
- Windows `-race` 仍为环境历史阻塞（`0xc0000139`）。
- 候选 EXE 停留在 `build/bin/testing/current/Q-Solver-candidate-change059.exe`，等待用户完成实机 GUI 人工验收后再决定是否晋升覆盖 `build/bin/Q-Solver.exe` 及授权双提交。
- 本次未执行 `git add` / `git commit` / `git push` / `release`。


## 2026-12-04 架构重构总结
- **核心收益**：临时知识库不再把旧考试路径和索引缓存残留在磁盘上，跨目录多次添加文件不再被后台索引锁死，删除或清空资料后即刻从活跃索引与预览中消失。
- **交付状态**：2026-12-04 经用户实机确认并明确授权，已完成稳定版原子晋升（`build/bin/Q-Solver.exe`，SHA-256 `BDC839F2D2A8F576A31D023327567C717F1A421473A1620BC387605E0C01DE06`）、Change 059 授权双提交与推送 `origin/dev/qsolver-custom`（不涉及 `main`/`upstream`/Release）。
