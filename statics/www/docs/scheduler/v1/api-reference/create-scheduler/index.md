# Create scheduler

`POST /schedulers`

Creates a scheduler in the project of the credential. Requires the owner role (see [Authentication](/docs/scheduler/v1/api-reference/)).

## Body

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Required. Up to 64 letters, digits, `-` or `_`. Unique in the project |
| `display_name` | string | Optional, up to 128 characters |
| `description` | string | Optional, up to 512 characters |

## Example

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

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `invalid_json` | The body is not valid JSON |
| 400 | `validation_error` | Missing or invalid `id`, or a text field too long |
| 409 | `conflict` | The project already has a scheduler with that id |
