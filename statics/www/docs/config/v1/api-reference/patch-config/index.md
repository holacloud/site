# Patch config

`PATCH /v0/configs/{config_id}` accepts only `name` and `description`. They are stored but are not part of the config, so the response is the config unchanged: this endpoint cannot change `entries`. To change a value, create a new config and delete the old one.

## Authentication

Owner of the project: project API key, session with `X-Project` or workload credential. See [Authentication](/docs/config/v1/api-reference/).

## Request

```bash
curl -X PATCH "https://config.hola.cloud/v0/configs/3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "backend", "description": "Settings of the backend"}'
```

## Response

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
| 404 | `NotFound`: the config does not exist or belongs to another project |
