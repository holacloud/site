# 任务生命周期

任务在其时间到来之前处于 *已调度*（scheduled）状态，在 worker 持有其 lease 期间处于 *进行中*（in flight）状态，被确认后即消失。

```
enqueue ──▶ scheduled ──(time comes, reserve)──▶ in flight ──(DELETE)──▶ done
               ▲                                     │
               └──────────(lease expires)────────────┘
```

示例使用 `jobs` scheduler 和项目 API 密钥；参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

## 入队

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"id": "report-7", "future": "2026-12-21T08:00:00Z", "payload": {"report": 7}, "labels": ["reports"]}'
```

- `id`（必填）：在任务存在期间于 scheduler 内唯一；重复的 id 会得到 `409 task_already_exists`。
- `future`（RFC 3339 时间）或 `delay`（Go 时长，例如 `90s`、`5m`、`2h`）：二者必须且只能提供一个。
- `payload`（可选）：任意 JSON 值，原样返回。
- `labels`（可选）：最多 16 个字符串，每个最多 64 个字符。

响应：`202 Accepted`，响应体为空。

## 预留

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/reserve" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"worktime": "2m"}'
```

最早可用的任务会进入进行中状态，lease 时长为 `worktime`。如果没有可用任务，请求最多等待 `worktime`，然后返回 `204 No Content`，因此 worker 可以循环调用它。

```json
{"id": "report-7", "payload": {"report": 7}, "lease_expires_at": "2026-12-21T08:02:00Z", "labels": ["reports"]}
```

## 延长 lease

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/report-7/extend" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"extension": "1m"}'
```

延长时长会加到当前的过期时间上。响应：`{"lease_expires_at": "2026-12-21T08:03:00Z"}`。不处于进行中状态的任务（从未被预留，或其 lease 已过期）会返回 `404 task_not_found`。

## 确认或取消

```bash
curl -X DELETE "https://scheduler.hola.cloud/schedulers/jobs/tasks/report-7" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应 `204 No Content`。同一个调用也会移除仍处于已调度状态的任务，因此它也可以取消待执行的任务。

## 重新调度

将已调度的任务移到另一个时间，而无需删除它：

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/report-7/reschedule" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"delay": "15m"}'
```

发送 `future` 或 `delay`。响应 `204 No Content`。进行中的任务不能被重新调度（`409 task_in_flight`）。

## 列出和过滤

```bash
curl "https://scheduler.hola.cloud/schedulers/jobs/tasks?label=reports&scheduled_per_page=50" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应包含两个分页列表 `scheduled` 和 `inflight`，各自有独立的分页参数（`scheduled_page`、`scheduled_per_page`、`inflight_page`、`inflight_per_page`；默认每页 25 条，最多 100 条）。`label` 只保留带有该标签的任务；`search` 匹配 id、标签或 payload。参见[列出任务](/zh/docs/scheduler/v1/api-reference/list-tasks/)。

## 快照流

```bash
curl -N "https://scheduler.hola.cloud/schedulers/jobs/tasks/stream" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

这是一个 Server-Sent Events 流：立即发送一个 `snapshot` 事件，之后每当任务发生变化时再发送（每秒检查一次），并且每 15 秒发送一条 keep-alive 注释。它接受与任务列表相同的查询参数。

```
event: snapshot
data: {"scheduler_id":"jobs","generated_at":"2026-12-21T07:59:00Z","scheduled":[{"id":"report-7","future":"2026-12-21T08:00:00Z","payload":{"report":7},"labels":["reports"]}],"inflight":[],"scheduled_meta":{"page":1,"per_page":25,"total":1,"total_pages":1},"inflight_meta":{"page":1,"per_page":25,"total":0,"total_pages":0},"health":{"status":"ok","ready":true,"scheduled":1,"inflight":0,"scheduler_id":"jobs"}}
```

## 投递保证

- 至少一次：lease 过期的任务会被再次投递，因此请让你的 worker 具备幂等性，或在工作期间延长 lease。
- 任务保存在内存中。如果服务重启，已调度和进行中的任务都会丢失。
