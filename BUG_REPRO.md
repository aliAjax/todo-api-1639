# Bug 是什么

任务列表、用户列表和统计查询在访问数据库时使用了 `context.Background()`，没有把调用方传入的 context 传给 `database/sql`。因此请求取消或超时不会中止查询，调用方无法收到 `context.Canceled`。

# 如何触发

创建一个已取消的 context，再对已有用户调用任务列表：

```bash
go test ./internal/service -run TestListTasksHonorsCanceledContext -count=20
```

# 错误信息

测试得到 `ListTasks returned nil error for canceled context`，说明取消信号没有向下游传播。
