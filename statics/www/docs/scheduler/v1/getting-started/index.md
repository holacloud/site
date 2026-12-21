# Getting started

This guide creates a scheduler, enqueues a delayed task, reserves it like a worker would and acknowledges it.

## Prerequisites

- A project API key (console: **project > API keys**), exported as environment variables:

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

- [curl](https://curl.se/).

Every request below sends the `Api-Key` and `Api-Secret` headers. See [Projects, API keys and identity](/docs/platform/identity/) for sessions and workload credentials.

## 1. Create a scheduler

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"id": "jobs", "display_name": "Background jobs"}'
```

Response `201 Created`:

```json
{
  "scheduler": {
    "id": "jobs",
    "project_id": "project-123",
    "ready": true,
    "scheduled": 0,
    "inflight": 0,
    "display_name": "Background jobs",
    "created_at": "2026-12-20T10:00:00Z",
    "updated_at": "2026-12-20T10:00:00Z"
  }
}
```

The scheduler belongs to the project of the API key. You can also skip this step and use the `default` scheduler that every project has.

## 2. Enqueue a task

This task becomes available in 10 seconds:

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"id": "email-42", "delay": "10s", "payload": {"to": "user@example.com"}, "labels": ["email"]}'
```

Response: `202 Accepted` with an empty body. Use `future` (an RFC 3339 time) instead of `delay` to set an absolute time.

## 3. List the tasks

```bash
curl "https://scheduler.hola.cloud/schedulers/jobs/tasks" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{
  "scheduled": [
    {"id": "email-42", "future": "2026-12-20T10:00:10Z", "payload": {"to": "user@example.com"}, "labels": ["email"]}
  ],
  "inflight": [],
  "scheduled_meta": {"page": 1, "per_page": 25, "total": 1, "total_pages": 1},
  "inflight_meta": {"page": 1, "per_page": 25, "total": 0, "total_pages": 0}
}
```

## 4. Reserve the task

A worker asks for the next available task and a lease of `worktime`:

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/reserve" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"worktime": "30s"}'
```

If no task is available yet, the request waits up to `worktime` for one. Response `200 OK`:

```json
{
  "id": "email-42",
  "payload": {"to": "user@example.com"},
  "lease_expires_at": "2026-12-20T10:00:40Z",
  "labels": ["email"]
}
```

If nothing becomes available in that time, the response is `204 No Content`.

## 5. Acknowledge the task

When the work is done, delete the task before the lease expires:

```bash
curl -X DELETE "https://scheduler.hola.cloud/schedulers/jobs/tasks/email-42" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Response: `204 No Content`. If you do not acknowledge it, the task goes back to the queue when the lease expires.

## Next steps

- [Managing schedulers](/docs/scheduler/v1/managing-schedulers/)
- [Task lifecycle](/docs/scheduler/v1/task-lifecycle/): extend leases, reschedule, stream snapshots.
- [API reference](/docs/scheduler/v1/api-reference/)
