# 验证记录 04

## 构建与自动测试验证（2026-11-28，Windows 11 / PowerShell，分支 `dev/qsolver-custom`）

| 命令 | 退出码 | 结果 | 备注 |
|---|---|---|---|
| `go test ./... -count=1` | 0 | PASS | 全部 Go 测试包通过（含新增 `pkg/answersummary/question_type_test.go`、`pkg/questionbank/question_type_test.go`、`pkg/solution/solution_test.go`、`pkg/domain/prompts_test.go`、`app/solve_persistence_test.go` 端到端分段题型继承/覆盖/隔离测试） |
| `go vet ./...` | 0 | PASS | 无告警、无错误 |
| `go build ./...` | 0 | PASS | 全包编译通过 |
| `go mod verify` | 0 | PASS | `all modules verified` |
| `node pkg/mobile/web_dom_test.mjs` | 0 | PASS | 同步端 DOM 与双语/排版回归全部通过 |
| `frontend/*_test.mjs`（全部 20 份） | 0 | PASS | 含 `bilingual_layout_regression_test.mjs` 新增的题型提取、失败轮忽略与覆盖断言 |
| `npm --prefix frontend run build` | 0 | PASS | Vite 生产构建通过 |
| `git diff --check` | 0 | PASS | 无空白符/冲突标记问题 |
| Wails 固定 v2.11.0 叠加候选构建（Change 044 + Change 045） | 0 | PASS | `go run github.com/wailsapp/wails/v2/cmd/wails@v2.11.0 build -s -o Q-Solver-candidate-change045.exe -skipbindings -skipembedcreate -nosyncgomod -m -nocolour -v 1 -ldflags "-s -w" -tags prod`；`go version -m` 证实链接 `v2.11.0`；9 项受保护文件与全部 `releases/**` 零漂移 |
| `go test -race` | 未执行 | NOT_RUN | 沿用项目已知 Windows race 环境限制 |

## 候选构建产物（未晋升稳定版）

- 最新候选路径：`build/bin/testing/current/Q-Solver-candidate-change045.exe`（含 Change 044 同步端卡片对齐 + Change 045）
- 大小：`42,600,960` 字节
- SHA-256：`0E485E36BEECF6104DF135146486022BB49341893DDDD0C387218B9E651D4D85`
- 上一轮候选归档：`build/bin/archive/transient/Q-Solver-candidate-change045-rev1.exe`（SHA-256 `EC92EACC4D7C1ED9D993C2846D7290740C4AB8F2F3DE6BA5013FCFF04E0CB583`）
- 测试前稳定版副本：`build/bin/testing/current/Q-Solver-stable-before-test.exe`（SHA-256 `2885358371510B827ACE560C354FEE8775BECEB47555D7CE654B0FBE3EB1F15B`，与根目录稳定版一致）
- 清单：`build/bin/testing/current/SHA256SUMS`（根目录保持唯一 `Q-Solver.exe`，9 项保护文件与 `releases/**` 零漂移）

## 验收标准对照

- [x] `pkg/answersummary/question_type.go` 确定性解析与安全格式化验证通过。
- [x] `pkg/questionbank` 分段持久化、同段继承、新题型覆盖、重试排除、封段/下一套归零及续接恢复验证通过。
- [x] `pkg/solution` 非空注入当前 `user` 图片前且不进 system、零值无副作用验证通过。
- [x] `app/` 有题库持久化链路与无题库 epoch 兜底链路及全部边界清理验证通过。
- [x] `pkg/domain/prompts.go` 全局 `<SegmentQuestionTypeRules>` 与 `gen-speed` 适配契约通过。
- [x] 桌面端 `SolveView.vue` 当前分段题型记忆徽章提取与样式验证通过，未改 `frontend/wailsjs`。
- [ ] Windows GUI 与真实视觉模型针对“题型说明页 → 后续题继承 → 新题型覆盖 → 切换分段隔离”实测：`NEEDS_USER`。

## 结论

- 全部自动测试与构建门禁通过；因存在 `NEEDS_USER` 实机/真实模型验收项且尚未获提交授权，Change 045 保持“进行中 / 待人工验收 / 待提交”，**不标记正式 Close**。
