# Bug 是什么

任务和用户查询在遇到“不存在”的数据库结果时，使用 `%v` 包装原始错误，丢失了 repository 层定义的 sentinel error。上层服务因此无法用 `errors.Is` 识别 not found，接口会返回 500 而不是 404。

# 如何触发

对不存在的任务 ID 和用户 ID 调用服务层查询：

```bash
go test ./internal/service -run 'TestMissingTaskReturnsServiceNotFoundSentinel|TestMissingUserReturnsServiceNotFoundSentinel' -count=20
```

# 错误信息

测试得到 `query task 999: sql: no rows in result set` 和 `query user 999: sql: no rows in result set`，而不是预期的 `service.ErrTaskNotFound` / `service.ErrUserNotFound`。
