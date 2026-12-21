# Scheduler 健康状态

`GET /schedulers/{scheduler-id}/health`

返回 scheduler 中已调度和进行中的任务数量。需要项目凭证（参见[认证](/zh/docs/scheduler/v1/api-reference/)）。

## 示例

```bash
curl "https://scheduler.hola.cloud/schedulers/jobs/health" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应 `200 OK`：

```json
{"status": "ok", "ready": true, "scheduled": 4, "inflight": 1, "scheduler_id": "jobs"}
```

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `validation_error` | scheduler id 无效 |
| 404 | `not_found` | scheduler 不存在 |
