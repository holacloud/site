# 重新调度任务

`POST /schedulers/{scheduler-id}/tasks/{task-id}/reschedule`

将已调度的任务移到另一个时间，保留其 payload 和标签。需要 owner 角色（参见[认证](/zh/docs/scheduler/v1/api-reference/)）。

## 请求体

| 字段 | 类型 | 说明 |
|-------|------|-------------|
| `future` | string | RFC 3339 时间 |
| `delay` | string | 从现在起的 Go 时长，例如 `15m` |

二者必须且只能发送一个。

## 示例

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/email-43/reschedule" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"delay": "15m"}'
```

响应：`204 No Content`。

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `invalid_json` | 请求体不是有效的 JSON |
| 400 | `validation_error` | 同时提供或都未提供 `future` 和 `delay`，或值无效 |
| 404 | `not_found` | scheduler 不存在 |
| 404 | `task_not_found` | 任务不存在 |
| 409 | `task_in_flight` | 任务已被预留；请确认它或等待其 lease 过期 |
