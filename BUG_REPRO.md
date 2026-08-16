# Bug 是什么

统计仓储按低、中、高优先级逐条查询时，在循环内使用 `defer rows.Close()`，并且每轮只读取一行就不再继续耗尽 `rows`。上一轮的结果集没有关闭，占用了 SQLite 连接，后续优先级查询在等待连接时触发 context deadline。

# 如何触发

创建一个包含低、中、高优先级任务的用户，然后用短超时 context 调用统计服务：

```bash
go test ./internal/service -run TestStatsWithMultiplePriorityRowsClosesRowsBetweenQueries -count=20 -timeout=30s
```

# 错误信息

测试得到 `get stats: context deadline exceeded`，统计查询无法完成。
