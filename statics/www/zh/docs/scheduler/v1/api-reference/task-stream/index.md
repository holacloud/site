# 任务流

`GET /schedulers/{scheduler-id}/tasks/stream`

scheduler 任务的 [Server-Sent Events](https://developer.mozilla.org/docs/Web/API/Server-sent_events) 流。需要项目凭证（参见[认证](/zh/docs/scheduler/v1/api-reference/)）。

它接受与[列出任务](/zh/docs/scheduler/v1/api-reference/list-tasks/)相同的查询参数（分页、`label`、`search`）。

## 示例

```bash
curl -N "https://scheduler.hola.cloud/schedulers/jobs/tasks/stream" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应的 `Content-Type` 为 `text/event-stream`。第一个 `snapshot` 事件会立即发送；scheduler 每秒检查一次，只有在发生变化时才发送新的事件。每 15 秒发送一条 `: keep-alive` 注释。

```
event: snapshot
data: {"scheduler_id":"jobs","generated_at":"2026-12-20T10:05:00Z","scheduled":[{"id":"email-42","future":"2026-12-20T10:10:00Z","payload":{"to":"user@example.com"},"labels":["email"]}],"inflight":[],"scheduled_meta":{"page":1,"per_page":25,"total":1,"total_pages":1},"inflight_meta":{"page":1,"per_page":25,"total":0,"total_pages":0},"health":{"status":"ok","ready":true,"scheduled":1,"inflight":0,"scheduler_id":"jobs"}}
```

`data` 的字段与任务列表相同，另加 `scheduler_id`、`generated_at` 和 `health`（其中的数量是返回页面中的数量）。

## 错误

错误在流开始之前返回，与[列出任务](/zh/docs/scheduler/v1/api-reference/list-tasks/)相同：`400 validation_error`、`404 not_found`。
