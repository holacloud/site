# List schedulers

`GET /schedulers`

Lists the schedulers of the project, sorted by id. Requires a project credential (see [Authentication](/docs/scheduler/v1/api-reference/)).

## Query parameters

| Parameter | Description |
|-----------|-------------|
| `search` (or `q`) | Optional. Keeps schedulers whose id, display name or description contains the text (case-insensitive) |

## Example

```bash
curl "https://scheduler.hola.cloud/schedulers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Response `200 OK`:

```json
{
  "default_scheduler_id": "default",
  "schedulers": [
    {
      "id": "default",
      "project_id": "project-123",
      "ready": true,
      "scheduled": 0,
      "inflight": 0,
      "created_at": "2026-12-20T09:00:00Z",
      "updated_at": "2026-12-20T09:00:00Z"
    },
    {
      "id": "jobs",
      "project_id": "project-123",
      "ready": true,
      "scheduled": 4,
      "inflight": 1,
      "display_name": "Background jobs",
      "created_at": "2026-12-20T10:00:00Z",
      "updated_at": "2026-12-20T10:00:00Z"
    }
  ]
}
```

The `default` scheduler of the project is created the first time it is listed or used.
