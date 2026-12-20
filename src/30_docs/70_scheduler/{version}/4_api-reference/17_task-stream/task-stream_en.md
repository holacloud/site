# Task stream

`GET /schedulers/{scheduler-id}/tasks/stream`

A [Server-Sent Events](https://developer.mozilla.org/docs/Web/API/Server-sent_events) stream of the tasks of a scheduler. Requires a project credential (see [Authentication](/docs/scheduler/v1/api-reference/)).

It accepts the same query parameters as [List tasks](/docs/scheduler/v1/api-reference/list-tasks/) (pages, `label`, `search`).

## Example

```bash
curl -N "https://scheduler.hola.cloud/schedulers/jobs/tasks/stream" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

The response has `Content-Type: text/event-stream`. The first `snapshot` event is sent right away; the scheduler checks every second and sends a new one only when something changed. A `: keep-alive` comment is sent every 15 seconds.

```
event: snapshot
data: {"scheduler_id":"jobs","generated_at":"2026-12-20T10:05:00Z","scheduled":[{"id":"email-42","future":"2026-12-20T10:10:00Z","payload":{"to":"user@example.com"},"labels":["email"]}],"inflight":[],"scheduled_meta":{"page":1,"per_page":25,"total":1,"total_pages":1},"inflight_meta":{"page":1,"per_page":25,"total":0,"total_pages":0},"health":{"status":"ok","ready":true,"scheduled":1,"inflight":0,"scheduler_id":"jobs"}}
```

The `data` fields are those of the task list plus `scheduler_id`, `generated_at` and `health` (whose counts are those of the returned page).

## Errors

Errors are returned before the stream starts, as in [List tasks](/docs/scheduler/v1/api-reference/list-tasks/): `400 validation_error`, `404 not_found`.
