# 现状快照 — 01

## 1. 涉及文件清单

| 文件 | 现状 |
|---|---|
| `frontend/src/components/HistoryItem.vue` | `.history-item`（L72–84）为 `display: flex; flex-direction: column; overflow: hidden;` 但未设 `flex-shrink: 0`，在父级 `.history-content` 纵向 flex 容器中随条目增多被压缩。 |
| `frontend/src/components/SolveView.vue` | `toggleSessionEdit()` / `cancelSessionEdit()` 未调用 `api.restoreFocus()` / `api.removeFocus()`，导致主窗口保持 `WS_EX_NOACTIVATE`，行内输入框无法接收键盘输入。 |
