# Get scheduler

`GET /schedulers/{scheduler-id}`

Returns a scheduler of the project with its current task counts. Requires a project credential (see [Authentication](/docs/scheduler/v1/api-reference/)).

## Example

```bash
curl "https://scheduler.hola.cloud/schedulers/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Response `200 OK`:

```json
{
  "scheduler": {
    "id": "jobs",
    "project_id": "project-123",
    "ready": true,
    "scheduled": 4,
    "inflight": 1,
    "display_name": "Background jobs",
    "created_at": "2026-12-20T10:00:00Z",
    "updated_at": "2026-12-20T10:00:00Z"
  }
}
```

`GET /schedulers/default` always works: the default scheduler is created on first use.

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `validation_error` | Invalid scheduler id |
| 404 | `not_found` | The project has no scheduler with that id |
