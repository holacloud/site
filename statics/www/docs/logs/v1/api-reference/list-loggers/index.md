# List Loggers

`GET /v1/loggers` returns the loggers of the caller's project: the project logger first (it is created if missing), then the others by name.

```bash
curl "https://instantlogs.hola.cloud/v1/loggers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

An array of loggers, with the fields of [Get Logger](/docs/logs/v1/api-reference/get-logger/):

```json
[
  {
    "id": "logger-project-project-123",
    "name": "Project logs: project-123",
    "kind": "project",
    "project_id": "project-123",
    "...": "..."
  },
  {
    "id": "logger-5f0c2b9e-8f3a-4c41-9d0e-2a7b6c1d3e4f",
    "name": "app",
    "kind": "manual",
    "project_id": "project-123",
    "...": "..."
  }
]
```

A session without `X-Project` gets the loggers created before projects that the user owns.
