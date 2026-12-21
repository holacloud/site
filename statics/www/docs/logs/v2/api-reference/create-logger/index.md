# Create Logger

`POST /v1/loggers` creates a manual logger in the caller's project. Needs the owner role.

## Request body

| Field | Type | Description |
|-------|------|-------------|
| `name` | string | A name for the logger |

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "app"}'
```

## Response

`200 OK` with the new logger:

```json
{
  "id": "logger-5f0c2b9e-8f3a-4c41-9d0e-2a7b6c1d3e4f",
  "name": "app",
  "creation_date": "2026-12-20T10:00:00Z",
  "owners": ["user-123"],
  "api_keys": [],
  "usage": {
    "bytes_sent": 0,
    "bytes_received": 0,
    "bytes_filtered": 0,
    "num_ingests": 0,
    "num_filters": 0
  },
  "project_id": "project-123",
  "kind": "manual",
  "archive_limit": 1073741824
}
```

`owners` holds the user behind the call (the creator of the API key, for API keys). It is informative: access goes by project.

## Errors

| Status | When |
|--------|------|
| 401 | No credentials |
| 403 | No project (`project_required`), or the caller is not an owner (`forbidden`) |
