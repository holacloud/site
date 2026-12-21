# 列出 scheduler

`GET /schedulers`

列出项目中的 scheduler，按 id 排序。需要项目凭证（参见[认证](/zh/docs/scheduler/v1/api-reference/)）。

## 查询参数

| 参数 | 说明 |
|-----------|-------------|
| `search`（或 `q`） | 可选。只保留 id、显示名称或描述中包含该文本的 scheduler（不区分大小写） |

## 示例

```bash
curl "https://scheduler.hola.cloud/schedulers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应 `200 OK`：

```json
{
  "default_scheduler_id": "default",
  "schedulers": [
    {
      "id": "default",
      "project_id": "project-123",
      "ready": true,
      "scheduled": 0,
      "inflight": 0,
      "created_at": "2026-12-20T09:00:00Z",
      "updated_at": "2026-12-20T09:00:00Z"
    },
    {
      "id": "jobs",
      "project_id": "project-123",
      "ready": true,
      "scheduled": 4,
      "inflight": 1,
      "display_name": "Background jobs",
      "created_at": "2026-12-20T10:00:00Z",
      "updated_at": "2026-12-20T10:00:00Z"
    }
  ]
}
```

项目的 `default` scheduler 在首次被列出或使用时创建。
