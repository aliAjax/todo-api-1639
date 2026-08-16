# Bug 是什么

创建任务时，如果 `due_at` 留空，代码会无条件解引用任务上的到期时间指针。空指针解引用导致创建无到期日任务的请求直接 panic。

# 如何触发

创建一个用户，然后创建一条标题为 `no due date`、优先级为 `low` 且不传 `due_at` 的任务：

```bash
go test ./internal/service -run TestCreateTaskWithoutDueAtDoesNotPanic -count=20
```

# 错误信息

测试进程出现 `panic: runtime error: invalid memory address or nil pointer dereference`，调用栈指向创建任务的路径。
