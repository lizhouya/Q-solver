# 06-notes — 总结与注意事项

## 架构收拢与设计要点
- **单一真相源**：Go 三套导出模板与 `validate_export.mjs` 离线脚本同步维护 4 级大纲、`<details>` 折叠块、非编程块级答案与未闭合围栏自愈逻辑。
- **语义驱动取代字符串补丁**：同步端核心快捷键与底部截图 Dock 由 `mobile.ShortcutHint{ID, Primary}` 驱动，避免前端硬编码中文标签，同时对旧快照保留安全回退。
- **系统级契约不可被覆盖绕过**：`sourceLanguageFidelityRule` 与单次补充要求边界统一在 `BuildOrganizePromptWithCustomInstruction` 组合层生效，即使用户配置了自定义 `prompt.txt` 也不会丢失英文原文保真约束。

## 后续待办（Change 059 RAG 专项优化清单）
本轮核验及评审一并记录了 Change 059（未提交）中 3 处后续专项优化点（本轮未混入改动）：
1. 提升 `maxFiles` / `maxChunks` 索引上限并将 `"index chunk limit reached"` 改为中文友好提示；
2. PDF 提取升级为页级覆盖率与来源追踪；
3. `pkg/rag/service.go` 移除知识库来源后在索引重建完成前/重建失败时按当前活跃来源过滤命中，防止已移除资料被发送给解题模型。
