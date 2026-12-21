# Create config

`POST /v0/configs` creates a config in the caller's project. The body is `{"entries": {...}}`; each entry has `value` (string), `description` and `isSecret`. `id` and `project_id` are set by the service.

## Authentication

Owner of the project: project API key, session with `X-Project` or workload credential. See [Authentication](/docs/config/v1/api-reference/).

## Request

```bash
curl -X POST "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"entries": {"database.host": {"value": "db.example.com", "description": "Primary database"}, "feature.newCheckout": {"value": "true", "description": "Enable the new checkout"}}}'
```

## Response

`201 Created`:

```json
{
  "id": "3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c",
  "project_id": "project-123",
  "entries": {
    "database.host": {"description": "Primary database", "value": "db.example.com", "isSecret": false},
    "feature.newCheckout": {"description": "Enable the new checkout", "value": "true", "isSecret": false}
  }
}
```

## Errors

| Status | Description |
|--------|-------------|
| 400 | Malformed JSON body |
| 401 | `unauthenticated`: no valid credential |
| 403 | `project_required`: the credential has no project |
| 403 | `forbidden`: not an owner of the project |
| 500 | The body does not match the types (for example a non-string `value`, or an empty body) |
