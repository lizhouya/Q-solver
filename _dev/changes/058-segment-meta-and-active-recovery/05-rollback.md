# Change 058 — 回滚预案

## 代码回滚

- 本 Change 尚未提交前，如需回滚，仅还原 Change 058 涉及的后端与前端文件（注意保留 Change 055–057 的已验收改动，禁止使用 `git reset --hard` 或无差别 `git checkout -- .`）。
- 后端新增的 `UpdateQuestionBankSessionInfo` / `UpdateSessionInfo` / `NormalizeOrphanActiveSessions` / `SealSession` 均保持对旧版 `session.json` Schema v1/v2 兼容，不改变目录结构，回滚不会导致历史题库不可读。

## 产物回滚

- `build/bin/Q-Solver.exe` 在本 Change 候选验证期间保持不动；若候选版异常，直接继续使用根目录稳定版 `build/bin/Q-Solver.exe` 或 `build/bin/archive/transient/` 中带 `SHA256SUMS` 校验的前序候选 `Q-Solver-candidate-change057.exe`。
