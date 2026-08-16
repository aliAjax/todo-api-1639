# Todo API

一个使用 Go 标准库实现的待办事项后端 API。项目按企业级目录组织，使用 SQLite（`modernc.org/sqlite`，纯 Go、无 cgo）持久化数据，启动时自动建表。

## 目录结构

```text
.
├── cmd/server/main.go
├── internal
│   ├── config
│   ├── database
│   ├── handler
│   │   ├── task_handler.go
│   │   ├── user_handler.go
│   │   └── stats_handler.go
│   ├── middleware
│   ├── model
│   │   ├── task.go
│   │   ├── user.go
│   │   └── stats.go
│   ├── repository
│   │   ├── task_repository.go
│   │   ├── user_repository.go
│   │   └── stats_repository.go
│   ├── router
│   └── service
│       ├── task_service.go
│       ├── user_service.go
│       └── stats_service.go
├── Dockerfile
├── go.mod
└── go.sum
```

## 启动方式

本机无需安装 Go，可直接使用 Docker 构建和运行。

```bash
docker build -t todo-api .
docker run --rm -p 18084:8080 -v "$PWD/data:/app/data" todo-api
```

服务默认监听容器内 `8080`，映射到本机 `18084` 后可访问：

```bash
curl http://127.0.0.1:18084/healthz
```

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `PORT` | `8080` | HTTP 监听端口 |
| `DB_PATH` | `data/todo.db`（Docker 镜像内为 `/app/data/todo.db`） | SQLite 数据库文件路径 |

示例：

```bash
docker run --rm \
  -p 19090:9090 \
  -e PORT=9090 \
  -e DB_PATH=/app/data/custom.db \
  -v "$PWD/data:/app/data" \
  todo-api
```

## API 说明

统一返回格式：

```json
{"code":0,"message":"success","data":{}}
```

错误返回中 `code` 为对应 HTTP 状态码，`message` 为可读错误信息，`data` 为 `null`。

### 健康检查

```http
GET /healthz
```

### 用户

```http
POST /api/v1/users
GET  /api/v1/users
GET  /api/v1/users/{id}
```

创建用户：

```bash
curl -sS -X POST http://127.0.0.1:18084/api/v1/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice","email":"alice@example.com"}'
```

### 待办

```http
POST   /api/v1/todos
GET    /api/v1/todos
GET    /api/v1/todos/{id}
PATCH  /api/v1/todos/{id}
POST   /api/v1/todos/{id}/complete
DELETE /api/v1/todos/{id}
```

新增待办：

```bash
curl -sS -X POST http://127.0.0.1:18084/api/v1/todos \
  -H 'Content-Type: application/json' \
  -d '{"user_id":1,"title":"Buy milk","priority":"high","due_at":"2026-08-20T18:00:00Z"}'
```

`priority` 可选值为 `low`、`medium`、`high`，默认 `medium`。

`due_at` 接受 RFC3339 时间或 `YYYY-MM-DD`，例如 `2026-08-20T18:00:00Z` 或 `2026-08-20`。

修改内容、优先级、截止时间或状态：

```bash
curl -sS -X PATCH http://127.0.0.1:18084/api/v1/todos/1 \
  -H 'Content-Type: application/json' \
  -d '{"title":"Buy oat milk","priority":"medium"}'
```

标记完成：

```bash
curl -sS -X POST http://127.0.0.1:18084/api/v1/todos/1/complete
```

按状态和优先级筛选：

```bash
curl -sS 'http://127.0.0.1:18084/api/v1/todos?status=pending&priority=high'
```

也支持 `user_id` 查询参数：

```bash
curl -sS 'http://127.0.0.1:18084/api/v1/todos?user_id=1&status=pending'
```

### 统计

```http
GET /api/v1/stats
GET /api/v1/stats?user_id=1
```

```bash
curl -sS http://127.0.0.1:18084/api/v1/stats
```

## 验证清单

- 启动后 `/healthz` 返回正常。
- 新增用户、新增待办、设置优先级和截止时间。
- 修改待办内容。
- 标记完成。
- 按 `status` 和 `priority` 筛选列表。
- 删除待办。
- 统计接口返回总数、完成数、待办数及优先级分布。
- 验证完成后执行 `docker rm -f todo-api` 清理容器。
