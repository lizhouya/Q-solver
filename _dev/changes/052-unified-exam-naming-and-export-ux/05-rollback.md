# Change 052 — 回滚预案

1. 本次不改写已有磁盘分段 JSON Schema，未填预设时行为与原 `StartNextExam` 完全一致。
2. 回滚时还原上述后端 4 文件与前端 5 文件及测试文件即可；根目录稳定版 `build/bin/Q-Solver.exe` 未受影响。
