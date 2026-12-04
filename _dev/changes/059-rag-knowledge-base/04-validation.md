# 验证记录 — 04

## 1. 自动化验证结果（2026-12-04）

| 检查项 | 命令 | 结果 | 说明 |
|---|---|---|---|
| 全仓 Go 单元测试 | `go test ./... -count=1` | PASS | 全仓 23 个包全部通过，含 `pkg/rag`（含本机 Windows 截图与内存流 PDF WinRT OCR 实测）、`pkg/domain`、`pkg/solution`、`app` |
| Go race 检测 | `go test -race ./...` | BLOCKED | 既有 Windows 环境阻塞（`0xc0000139`），未宣称通过 |
| Go 静态检查 | `go vet ./...` | PASS | 0 警告 |
| Go 全仓构建 | `go build ./...` | PASS | 通过 |
| Go 依赖校验 | `go mod verify` | PASS | `all modules verified`；`go.mod` / `go.sum` 零变更 |
| 桌面前端回归测试 | `frontend/*_test.mjs`（22 份，含新增 `rag_ui_regression_test.mjs`） | PASS | 22/22 全部通过 |
| Mobile DOM 回归测试 | `node pkg/mobile/web_dom_test.mjs` | PASS | 通过 |
| 前端生产构建 | `npm --prefix frontend run build` | PASS | Vite 构建通过 |
| Wails 候选生产构建（重构版） | `wails build -skipbindings -skipembedcreate -nosyncgomod -m -nocolour -v 1 -ldflags "-s -w" -tags prod -o Q-Solver-candidate-change059-r2.exe` | PASS | 生成于 `build/bin/testing/current/Q-Solver-candidate-change059-r2.exe`；已清理 Wails CLI v2.16 生成的 `frontend/wailsjs/runtime/*` 噪音 |
| 独立隔离终审（初版） | `codex_review` Round 1 (`01a24086-6c4f-77a0-b07b-bd9b29094ba9`) & Round 2 (`01a24092-9b8c-7633-b9eb-bcb95ad0cc97`) | 已全量修复 | 初版 6+3 项挡上线均已修复 |
| 独立隔离终审（临时知识库重构版） | `codex_review` Round 1 (`01a24189-afc2-7510-ba67-315b6f703e6c`) & Round 2 (`01a2418e-2a11-7aa2-8587-92db0b23ee87`) | 已修复并复测通过 | 修复了移除后试检索残留、异步迟到预览与 revision-0 覆盖、`StillValidForSolve` 带 `Generation` 复核、清空失败分支预览失效、`NextExamConfirm` 返回值检查与归档同步 |
| 空白与边界检查 | `git diff --check` & `git status --short` | PASS | 仅包含预期 Change 059 业务与治理文件，`go.mod`/`go.sum`/`frontend/wailsjs/*` 零漂移 |

## 2. 稳定版晋升与归档产物信息（2026-12-04 用户授权晋升）

- 当前根目录唯一稳定版：`build/bin/Q-Solver.exe`（集成 Change 059 + 060 + 061 + 062 + 063）
  - 大小：`43,637,248` 字节（~41.62 MiB）
  - SHA-256：`BDC839F2D2A8F576A31D023327567C717F1A421473A1620BC387605E0C01DE06`
  - 实际链接 Wails 版本：`github.com/wailsapp/wails/v2 v2.11.0`（`go version -m` 核验）
- 被替代旧稳定版归档：`build/bin/archive/superseded/change-059/Q-Solver-before-change059.exe`（SHA-256 `D85E3FF5F4E4200937BCBA5196B490C24C383A6EBEA5E68D81628C8CB5920D24`，已写 `SHA256SUMS`）
- 验证候选归档：`build/bin/archive/validation/change-059/Q-Solver-candidate-change059-r2.exe`（SHA-256 `BDC839F2D2A8F576A31D023327567C717F1A421473A1620BC387605E0C01DE06`，已写 `SHA256SUMS`）
- `build/bin/testing/current/`：已清空；`build/bin/releases/`：未改动。

## 3. 人工实机验收状态

- 用户已完成候选包实机验证并明确授权提交、晋升稳定版与推送 `origin/dev/qsolver-custom`；`go test -race ./...` 保持如实标注为 Windows 宿主环境 `BLOCKED`（`0xc0000139`）。
