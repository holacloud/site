# 更新 scheduler（PATCH）

`PATCH /schedulers/{scheduler-id}`

修改 scheduler 的显示名称或描述。未发送的字段保持不变；空字符串会清空字段。id 不能修改。需要 owner 角色（参见[认证](/zh/docs/scheduler/v1/api-reference/)）。[`PUT`](/zh/docs/scheduler/v1/api-reference/update-scheduler/) 的作用完全相同。

## 请求体

| 字段 | 类型 | 说明 |
|-------|------|-------------|
| `display_name` | string | 可选，最多 128 个字符 |
| `description` | string | 可选，最多 512 个字符 |

至少发送其中一个。

## 示例

```bash
curl -X PATCH "https://scheduler.hola.cloud/schedulers/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"description": "Nightly and hourly jobs"}'
```

响应 `200 OK`：

```json
{
  "scheduler": {
    "id": "jobs",
    "project_id": "project-123",
    "ready": true,
    "scheduled": 4,
    "inflight": 1,
    "display_name": "Background jobs",
    "description": "Nightly and hourly jobs",
    "created_at": "2026-12-20T10:00:00Z",
    "updated_at": "2026-12-20T10:30:00Z"
  }
}
```

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `invalid_json` | 请求体不是有效的 JSON |
| 400 | `validation_error` | 未发送任何字段，或某个字段过长 |
| 404 | `not_found` | scheduler 不存在 |
