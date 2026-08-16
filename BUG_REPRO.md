# Bug 是什么

统计接口的优先级计数是并发加载的。当前实现把 `WaitGroup.Add` 放在 goroutine 内部，并且在多个 goroutine 中直接写入同一个 `map`，导致调用可能提前返回、低/中/高优先级计数丢失，并在启用 race detector 时报告数据竞争。

# 如何触发

创建一个用户，并分别创建低、中、高三个优先级的任务，然后调用统计服务获取该用户的统计信息：

```bash
go test ./internal/service -run TestStatsServiceReturnsAllPriorityBuckets -count=20 -race
```

# 错误信息

测试出现 `priority low/medium/high count = 0, want 1`，并伴随 `WARNING: DATA RACE`。普通运行下统计结果中的 `by_priority` 可能缺少计数。
