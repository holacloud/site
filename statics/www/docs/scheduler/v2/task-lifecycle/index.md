# Task lifecycle

A task is *scheduled* until its time comes, *in flight* while a worker holds its lease, and disappears when it is acknowledged.

```
enqueue ──▶ scheduled ──(time comes, reserve)──▶ in flight ──(DELETE)──▶ done
               ▲                                     │
               └──────────(lease expires)────────────┘
```

The examples use the `jobs` scheduler and a project API key; see [Projects, API keys and identity](/docs/platform/identity/).

## Enqueue

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"id": "report-7", "future": "2026-12-21T08:00:00Z", "payload": {"report": 7}, "labels": ["reports"]}'
```

- `id` (required): unique in the scheduler while the task exists; a duplicate gets `409 task_already_exists`.
- `future` (RFC 3339 time) or `delay` (Go duration such as `90s`, `5m`, `2h`): exactly one of them.
- `payload` (optional): any JSON value, returned as is.
- `labels` (optional): up to 16 strings of up to 64 characters.

Response: `202 Accepted`, empty body.

## Reserve

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/reserve" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"worktime": "2m"}'
```

The earliest available task moves to in flight with a lease of `worktime`. If none is available, the request waits up to `worktime` and then answers `204 No Content`, so a worker can call it in a loop.

```json
{"id": "report-7", "payload": {"report": 7}, "lease_expires_at": "2026-12-21T08:02:00Z", "labels": ["reports"]}
```

## Extend the lease

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/report-7/extend" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"extension": "1m"}'
```

The extension is added to the current expiry. Response: `{"lease_expires_at": "2026-12-21T08:03:00Z"}`. A task that is not in flight (never reserved, or its lease already expired) answers `404 task_not_found`.

## Acknowledge or cancel

```bash
curl -X DELETE "https://scheduler.hola.cloud/schedulers/jobs/tasks/report-7" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Response `204 No Content`. The same call removes a task that is still scheduled, so it also cancels pending tasks.

## Reschedule

Move a scheduled task to another time without deleting it:

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/report-7/reschedule" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"delay": "15m"}'
```

Send `future` or `delay`. Response `204 No Content`. A task in flight cannot be rescheduled (`409 task_in_flight`).

## List and filter

```bash
curl "https://scheduler.hola.cloud/schedulers/jobs/tasks?label=reports&scheduled_per_page=50" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

The response has two paginated lists, `scheduled` and `inflight`, each with its own page parameters (`scheduled_page`, `scheduled_per_page`, `inflight_page`, `inflight_per_page`; 25 per page by default, 100 at most). `label` keeps tasks with that label; `search` matches the id, labels or payload. See [List tasks](/docs/scheduler/v1/api-reference/list-tasks/).

## Stream snapshots

```bash
curl -N "https://scheduler.hola.cloud/schedulers/jobs/tasks/stream" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

A Server-Sent Events stream: a `snapshot` event right away and then every time the tasks change (checked every second), plus a keep-alive comment every 15 seconds. It accepts the same query parameters as the task list.

```
event: snapshot
data: {"scheduler_id":"jobs","generated_at":"2026-12-21T07:59:00Z","scheduled":[{"id":"report-7","future":"2026-12-21T08:00:00Z","payload":{"report":7},"labels":["reports"]}],"inflight":[],"scheduled_meta":{"page":1,"per_page":25,"total":1,"total_pages":1},"inflight_meta":{"page":1,"per_page":25,"total":0,"total_pages":0},"health":{"status":"ok","ready":true,"scheduled":1,"inflight":0,"scheduler_id":"jobs"}}
```

## Delivery guarantees

- At least once: a task whose lease expires is delivered again, so make your workers idempotent or extend the lease while they work.
- Tasks live in memory. If the service restarts, scheduled and in-flight tasks are lost.
