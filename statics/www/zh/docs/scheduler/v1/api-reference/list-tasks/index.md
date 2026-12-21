# 列出任务

`GET /schedulers/{scheduler-id}/tasks`

以两个分别分页的列表返回 scheduler 中已调度和进行中的任务。需要项目凭证（参见[认证](/zh/docs/scheduler/v1/api-reference/)）。

## 查询参数

| 参数 | 默认值 | 说明 |
|-----------|---------|-------------|
| `scheduled_page` | 1 | `scheduled` 列表的页码 |
| `scheduled_per_page` | 25 | `scheduled` 的每页条数（最多 100） |
| `inflight_page` | 1 | `inflight` 列表的页码 |
| `inflight_per_page` | 25 | `inflight` 的每页条数（最多 100） |
| `label` | | 只保留带有该标签的任务（不区分大小写） |
| `search` | | 只保留 id、标签或 payload 中包含该文本的任务（不区分大小写，最多 256 个字符） |

## 示例

```bash
curl "https://scheduler.hola.cloud/schedulers/jobs/tasks?label=email" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应 `200 OK`：

```json
{
  "scheduled": [
    {"id": "email-43", "future": "2026-12-20T10:20:00Z", "payload": {"to": "other@example.com"}, "labels": ["email"]}
  ],
  "inflight": [
    {"id": "email-42", "future": "2026-12-20T10:10:00Z", "lease_expires_at": "2026-12-20T10:11:30Z", "payload": {"to": "user@example.com"}, "labels": ["email"]}
  ],
  "scheduled_meta": {"page": 1, "per_page": 25, "total": 1, "total_pages": 1},
  "inflight_meta": {"page": 1, "per_page": 25, "total": 1, "total_pages": 1},
  "applied_filters": {"label": "email"}
}
```

`future` 是任务变为（或将变为）可用的时间；`lease_expires_at` 只出现在进行中的任务上。`applied_filters` 只在使用了 `label` 或 `search` 时出现。

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `validation_error` | 某个分页参数不是正整数，或过滤条件过长 |
| 404 | `not_found` | scheduler 不存在 |
