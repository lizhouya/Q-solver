# Change 048 — 双子界面（「创建 API」+「模式编排」）前后端整体重建

## 1. 需求背景

用户在 Change 047 候选版实测后指出两处架构体验问题并明确要求对两个子界面的前后端做整体重建：

1. **子界面 1「创建 API」**：
   - 旧版把厂商预设藏在「高级设置」中、且协议只暴露 `openai_chat` 与 `custom_json`，用户需要**直接在前台自选厂商**（如 OpenAI、Anthropic Claude、Google Gemini、DeepSeek、OpenRouter、硅基流动、阿里百炼、智谱、Moonshot、火山方舟、Ollama、CCR、自定义）并支持原生流式协议。
   - 旧版顶部「已配置连接」下拉框把“管理 API 接口”与“激活当前唯一模型”耦合在一起，拆分为双子界面后显得多余且与「模式编排」职责重叠。用户确认：**改为顶部紧凑的「已保存 API 列表」卡片栏（仅用于查看、编辑、删除与新增 API，保存 API 时不强行抢占主模型）**。
2. **数据模型与子界面 2「模式编排」**：
   - 用户确认重建后端数据结构：**1 条 API 接口支持导入并保存多个模型**（`ImportedModels []string`），在「模式编排」中，主模型、辅模型、备用模型均按 **`[选择 API 接口] + [选择该接口下的具体模型]`** 二级联动选择。
   - 核心收益：同一个多模型接口（如 OpenRouter、CCR、硅基流动、中转站）只需创建保存 1 次，即可给主路和辅路分配不同模型进行双路竞速或智能对冲。

## 2. 目标与边界

- **范围内**：
  - `pkg/config`：`ConnectionProfile` 新增 `ProviderID`、`ImportedModels []string`；`Config` 新增 `PrimaryModel`、`SecondaryModel`、`FallbackModel`；规范化与删除联动；`ApplyProfileToActiveConnection` 保留显式 `PrimaryModel`。
  - `pkg/llm`：`RouterProvider` 升级为 `(ProfileID, Model)` 级构建与去重，允许同一 API 接口的不同模型并发竞速/对冲/回退。
  - `app`：扩展 `ConnectionProfileSummary` / `ConnectionProfileDraft` 携带 `providerId`、`models` 与 `activate` 标记（从「创建 API」保存默认只入库不抢占主模型，首次建库除外）；新增 `SaveOrchestrationSettings` 独立持久化模式编排；同步 `countConfiguredRoutingLanes` 按 `(ProfileID, Model)` 去重。
  - `frontend`：彻底重构「创建 API」与「模式编排」双子界面——顶部紧凑「已保存 API」卡片栏 + 前置自选厂商芯片 + 多模型导入与勾选/增删保存 + 「模式编排」三级槽位两级联动（API + 模型）与独立保存；同步更新受影响的前端回归测试以匹配新架构契约。
- **范围外**：
  - 不新增任何第三方 Go/NPM 依赖；
  - 不修改 `main` 分支，未经授权不提交/推送/发布，不覆盖根目录稳定版 `build/bin/Q-Solver.exe`。

## 3. 验收标准

1. **后端单测**：`pkg/config`、`pkg/llm`、`app` 覆盖多模型入库（`ImportedModels` 去重与上限）、不抢占主模型的仓库保存、同 API 不同模型双路竞速/对冲/回退、删除 API 清空对应槽位引用与模型名、`SaveOrchestrationSettings` 独立保存。
2. **前端与回归验证**：全部 `frontend/*_test.mjs`、`node pkg/mobile/web_dom_test.mjs`、`npm --prefix frontend run build`、`go test ./... -count=1`、`go vet ./...`、`go build ./...`、`go mod verify`、`git diff --check` 全通过。
3. **候选构建**：产出 `build/bin/testing/current/Q-Solver-candidate-change048.exe`，核验 `v2.11.0`、SHA-256、稳定版不动与受保护文件零漂移；真实 GUI 与多厂商实测记为 `NEEDS_USER`。
