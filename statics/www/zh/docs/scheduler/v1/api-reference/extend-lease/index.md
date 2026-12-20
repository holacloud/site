# 延长 lease

`POST /schedulers/{scheduler-id}/tasks/{task-id}/extend`

为 worker 已预留的任务提供更多时间。延长时长会加到当前 lease 的过期时间上。需要 owner 角色（参见[认证](/zh/docs/scheduler/v1/api-reference/)）。

## 请求体

| 字段 | 类型 | 说明 |
|-------|------|-------------|
| `extension` | string | 必填。正的 Go 时长，例如 `30s` 或 `5m` |

## 示例

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/email-42/extend" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"extension": "1m"}'
```

响应 `200 OK`：

```json
{"lease_expires_at": "2026-12-20T10:12:30Z"}
```

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `invalid_json` | 请求体不是有效的 JSON |
| 400 | `validation_error` | `extension` 缺失或无效 |
| 400 | `invalid_lease` | `extension` 为零或负数 |
| 404 | `not_found` | scheduler 不存在 |
| 404 | `task_not_found` | 任务不在进行中（未被预留，或其 lease 已过期） |
