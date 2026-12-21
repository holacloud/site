# List configs

`GET /v0/configs` returns all the configs of the caller's project.

## Authentication

Any identity of the project: project API key, session with `X-Project` or workload credential. See [Authentication](/docs/config/v1/api-reference/).

## Request

```bash
curl "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

```json
[
  {
    "id": "3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c",
    "project_id": "project-123",
    "entries": {
      "database.host": {"description": "Primary database", "value": "db.example.com", "isSecret": false},
      "feature.newCheckout": {"description": "Enable the new checkout", "value": "true", "isSecret": false}
    }
  }
]
```

## Errors

| Status | Description |
|--------|-------------|
| 401 | `unauthenticated`: no valid credential |
| 403 | `project_required`: the credential has no project |
