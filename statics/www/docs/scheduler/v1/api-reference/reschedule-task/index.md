# Reschedule task

`POST /schedulers/{scheduler-id}/tasks/{task-id}/reschedule`

Moves a scheduled task to another time, keeping its payload and labels. Requires the owner role (see [Authentication](/docs/scheduler/v1/api-reference/)).

## Body

| Field | Type | Description |
|-------|------|-------------|
| `future` | string | RFC 3339 time |
| `delay` | string | Go duration from now, such as `15m` |

Send exactly one of them.

## Example

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/email-43/reschedule" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"delay": "15m"}'
```

Response: `204 No Content`.

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `invalid_json` | The body is not valid JSON |
| 400 | `validation_error` | Both or neither of `future` and `delay`, or an invalid value |
| 404 | `not_found` | The scheduler does not exist |
| 404 | `task_not_found` | The task does not exist |
| 409 | `task_in_flight` | The task is reserved; acknowledge it or wait for its lease to expire |
