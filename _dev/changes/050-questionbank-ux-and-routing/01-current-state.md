# Change 050 — 现状快照（动手前）

记录时间：2026-11-30  
所在分支：`dev/qsolver-custom`（HEAD `c3ba10e`，工作区干净）

- `app/questionbank.go`：`questionBankExportConfigForLocked` 在 `cfg.APIKey == ""` 时返回错误；整理入口调用 `llm.NewProvider(cfg)` 未接入 `RouterProvider`；缺少打开导出目录、重命名分段与删除历史归档分段接口。
- `pkg/questionbank/organize.go`：`organizeSession` 单线程顺序遍历记录并调用 `provider.GenerateContent`。
- `frontend/src/components/QuestionBankPanel.vue`：
  - 顶部「当前 / 上一分段」仅提供「结束本段」「清空本段」，缺少「导出本段…」；
  - 历史分段卡片仅提供「继续此分段」「重新导出…」，缺少重命名与删除归档分段；
  - 「最近导出结果」仅展示 `<code>` 路径，无打开目录/复制路径按钮；
  - `.qb-panel` 背景使用带透明度的 `--surface-elevated`，透出底层水印。
