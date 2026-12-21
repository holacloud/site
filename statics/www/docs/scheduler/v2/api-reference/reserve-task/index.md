# Reserve task

`POST /schedulers/{scheduler-id}/tasks/reserve`

Takes the earliest available task and leases it to the caller for `worktime`. If no task is available, the request waits up to `worktime` for one. Requires the owner role (see [Authentication](/docs/scheduler/v1/api-reference/)).

## Body

| Field | Type | Description |
|-------|------|-------------|
| `worktime` | string | Required. Positive Go duration, such as `30s` or `2m`: the lease, and the longest wait |

## Example

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/reserve" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"worktime": "30s"}'
```

Response `200 OK`:

```json
{
  "id": "email-42",
  "payload": {"to": "user@example.com"},
  "lease_expires_at": "2026-12-20T10:10:30Z",
  "labels": ["email"]
}
```

If no task becomes available within `worktime`, the response is `204 No Content` with an empty body.

Acknowledge the task with [`DELETE`](/docs/scheduler/v1/api-reference/acknowledge-task/) before `lease_expires_at`, or [extend the lease](/docs/scheduler/v1/api-reference/extend-lease/). Otherwise it goes back to the queue.

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `invalid_json` | The body is not valid JSON |
| 400 | `validation_error` | Missing, invalid or non-positive `worktime` |
| 404 | `not_found` | The scheduler does not exist |
