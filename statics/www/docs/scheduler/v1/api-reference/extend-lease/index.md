# Extend lease

`POST /schedulers/{scheduler-id}/tasks/{task-id}/extend`

Gives a worker more time on a task it reserved. The extension is added to the current lease expiry. Requires the owner role (see [Authentication](/docs/scheduler/v1/api-reference/)).

## Body

| Field | Type | Description |
|-------|------|-------------|
| `extension` | string | Required. Positive Go duration, such as `30s` or `5m` |

## Example

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/email-42/extend" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"extension": "1m"}'
```

Response `200 OK`:

```json
{"lease_expires_at": "2026-12-20T10:12:30Z"}
```

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `invalid_json` | The body is not valid JSON |
| 400 | `validation_error` | Missing or invalid `extension` |
| 400 | `invalid_lease` | `extension` is zero or negative |
| 404 | `not_found` | The scheduler does not exist |
| 404 | `task_not_found` | The task is not in flight (not reserved, or its lease already expired) |
