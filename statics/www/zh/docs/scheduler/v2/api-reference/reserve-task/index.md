# 预留任务

`POST /schedulers/{scheduler-id}/tasks/reserve`

取出最早可用的任务，并将其以 `worktime` 时长租给调用者。如果没有可用任务，请求最多等待 `worktime`。需要 owner 角色（参见[认证](/zh/docs/scheduler/v1/api-reference/)）。

## 请求体

| 字段 | 类型 | 说明 |
|-------|------|-------------|
| `worktime` | string | 必填。正的 Go 时长，例如 `30s` 或 `2m`：既是 lease 时长，也是最长等待时间 |

## 示例

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/reserve" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"worktime": "30s"}'
```

响应 `200 OK`：

```json
{
  "id": "email-42",
  "payload": {"to": "user@example.com"},
  "lease_expires_at": "2026-12-20T10:10:30Z",
  "labels": ["email"]
}
```

如果在 `worktime` 内没有任务变为可用，响应为 `204 No Content`，响应体为空。

请在 `lease_expires_at` 之前用 [`DELETE`](/zh/docs/scheduler/v1/api-reference/acknowledge-task/) 确认任务，或[延长 lease](/zh/docs/scheduler/v1/api-reference/extend-lease/)。否则任务会回到队列中。

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `invalid_json` | 请求体不是有效的 JSON |
| 400 | `validation_error` | `worktime` 缺失、无效或不是正数 |
| 404 | `not_found` | scheduler 不存在 |
