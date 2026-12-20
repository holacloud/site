# Enqueue task

`POST /schedulers/{scheduler-id}/tasks`

Adds a task that becomes available at a given time. Requires the owner role (see [Authentication](/docs/scheduler/v1/api-reference/)).

## Body

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Required. Unique in the scheduler while the task exists |
| `future` | string | RFC 3339 time when the task becomes available |
| `delay` | string | Go duration from now, such as `30s`, `5m` or `1h30m` |
| `payload` | any JSON | Optional. Returned as is when the task is reserved |
| `labels` | string[] | Optional. Up to 16 labels of up to 64 characters; duplicates are removed |

Send exactly one of `future` and `delay`.

## Example

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"id": "email-42", "delay": "10m", "payload": {"to": "user@example.com"}, "labels": ["email"]}'
```

Response: `202 Accepted` with an empty body.

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `invalid_json` | The body is not valid JSON |
| 400 | `validation_error` | Missing `id`, both or neither of `future` and `delay`, invalid time or duration, too many or too long labels |
| 404 | `not_found` | The scheduler does not exist |
| 409 | `task_already_exists` | A task with that id is already scheduled or in flight |
