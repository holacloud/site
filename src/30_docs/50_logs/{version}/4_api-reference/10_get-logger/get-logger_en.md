# Get Logger

`GET /v1/loggers/{id}` returns a logger of the caller's project. It also works for a logger banned by the platform, to see `banned`.

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

```json
{
  "id": "logger-5f0c2b9e-8f3a-4c41-9d0e-2a7b6c1d3e4f",
  "name": "app",
  "creation_date": "2026-12-20T10:00:00Z",
  "owners": ["user-123"],
  "api_keys": [],
  "usage": {
    "bytes_sent": 11,
    "bytes_received": 17,
    "bytes_filtered": 17,
    "num_ingests": 1,
    "num_filters": 1
  },
  "project_id": "project-123",
  "kind": "manual",
  "archive_limit": 1073741824,
  "archive": {
    "bytes": 0,
    "limit": 1073741824,
    "blocks": 0
  }
}
```

| Field | Description |
|-------|-------------|
| `kind` | `project` (the project logger) or `manual` |
| `usage` | Bytes and requests since the logger was created |
| `archive_limit` | Bytes of archive kept on disk |
| `archive` | Archive in use: bytes and number of blocks |
| `banned` | Only present if the platform banned the logger: `date`, `reason`, `by` |
| `owners`, `api_keys` | Deprecated per-logger access |

## Errors

| Status | When |
|--------|------|
| 401 | No credentials |
| 403 | The logger belongs to another project |
