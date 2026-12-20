# Update scheduler (PATCH)

`PATCH /schedulers/{scheduler-id}`

Changes the display name or the description of a scheduler. Fields that are not sent are kept; an empty string clears a field. The id cannot be changed. Requires the owner role (see [Authentication](/docs/scheduler/v1/api-reference/)). [`PUT`](/docs/scheduler/v1/api-reference/update-scheduler/) does exactly the same.

## Body

| Field | Type | Description |
|-------|------|-------------|
| `display_name` | string | Optional, up to 128 characters |
| `description` | string | Optional, up to 512 characters |

Send at least one of them.

## Example

```bash
curl -X PATCH "https://scheduler.hola.cloud/schedulers/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"description": "Nightly and hourly jobs"}'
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
    "description": "Nightly and hourly jobs",
    "created_at": "2026-12-20T10:00:00Z",
    "updated_at": "2026-12-20T10:30:00Z"
  }
}
```

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `invalid_json` | The body is not valid JSON |
| 400 | `validation_error` | No field sent, or a field too long |
| 404 | `not_found` | The scheduler does not exist |
