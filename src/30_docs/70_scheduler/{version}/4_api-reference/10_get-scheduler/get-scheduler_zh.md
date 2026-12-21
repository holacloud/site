# 获取 scheduler

`GET /schedulers/{scheduler-id}`

返回项目中的一个 scheduler 及其当前任务数量。需要项目凭证（参见[认证](/zh/docs/scheduler/v1/api-reference/)）。

## 示例

```bash
curl "https://scheduler.hola.cloud/schedulers/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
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
    "created_at": "2026-12-20T10:00:00Z",
    "updated_at": "2026-12-20T10:00:00Z"
  }
}
```

`GET /schedulers/default` 总是可用：默认 scheduler 在首次使用时创建。

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `validation_error` | scheduler id 无效 |
| 404 | `not_found` | 项目中没有具有该 id 的 scheduler |
