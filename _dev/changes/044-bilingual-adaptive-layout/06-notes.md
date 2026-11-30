# 总结与注意事项 06

## 变更摘要

Change 044 围绕“英文题 / 要求用英语解答时的双语回答与多端自适应排版”完成两层优化：

1. **提示词层**：在 `pkg/domain/prompts.go` 中为英文题及要求用英语作答的题目加入中英双语规范；对英语口语/开放问答题定位大学英语四六级（CET-4/CET-6）左右的自然实用表达，要求按意群拆分为 2～4 个简短段落并使用 `**EN:**` / `**ZH:**` 成对输出，同时在末尾 `## 最终答案汇总` 的“可填写答案”列保留单行纯英文内容以便直接复制；同步更新 `gen-speed` 快速模式规则。
2. **展示层**：桌面端与手机同步端同步识别成对双语段落（兼容紧邻换行、空行分隔、常见中英文标签变体与流式单边状态，并豁免代码块、严格防 XSS）并渲染为响应式 `.bilingual-pair` 卡片——宽显示区自动左右并排对照（左英右中），窄悬浮窗/手机竖屏自动上下紧凑对照（英上中下），同时为 Markdown 表格增加 `.md-table-wrap` 横向滚动容器防止窄屏撑破布局。

## 经验与踩坑

| 现象 / 坑 | 原因 | 结论 / 建议 |
|---|---|---|
| `marked.parse` 对紧邻换行的两行会合进同一个 `<p>`，而同步端自研渲染器会拆成逐行处理 | CommonMark 段落合并规则与逐行解析器行为不同 | 桌面端 `bilingual-markdown.js` 同时处理单 `<p>` 内紧邻换行与相邻独立 `<p>` 合并；同步端向前窥视允许隔 0～1 个空行配对，两端行为完全对齐 |
| 桌面端回归测试导入 `.js` 时 Node 提示 `MODULE_TYPELESS_PACKAGE_JSON` 警告 | `frontend/package.json` 未设 `"type": "module"`（属于受保护依赖配置，本次不改） | 测试可正常通过；如需消除警告可在后续专门的前端工程 Change 中评估是否设置 module type |

## 对本项目后续的影响

- 新增纯工具模块 `frontend/src/utils/bilingual-markdown.js` 与回归测试 `frontend/bilingual_layout_regression_test.mjs`，无新增第三方依赖、无配置/数据库/协议破坏性变更。
- 后续如果希望在桌面端单独提供“仅复制英文回答”按钮，或增加“英语难度档位（四六级/雅思）”用户设置项，可在不改动当前双语卡片协议的基础上平滑扩展。

## 遗留项与 TODO

- `NEEDS_USER`：用户在真实 Windows GUI 宽窗/窄窗与手机同步端测试英文口语题（如 `When you study, do you prefer listening to music or focusing without it?`）并确认观感与回答自然度。
- 若用户需要立即通过独立 EXE 实测，可按 `_dev/build-artifact-policy.md` 与 `CLAUDE.md` 第 6.1 节构建 `Q-Solver-candidate-change044.exe`（不覆盖根目录稳定版）。
- 尚未执行 Git 暂存、双提交或推送，等待用户明确授权。
