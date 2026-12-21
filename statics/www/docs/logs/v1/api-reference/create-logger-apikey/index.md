# Create Logger API Key

> Deprecated: use [project API keys](/docs/platform/identity/), which work with every logger of the project and every service.

`POST /v1/loggers/{id}/apiKeys` creates a key that gives full access (read, ingest and manage) to one logger only. Needs the owner role.

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/apiKeys" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "ci"}'
```

## Response

The `secret` is returned only once:

```json
{
  "name": "ci",
  "key": "3b9f6c2e-1d4a-4f0b-9c8e-7a6d5e4f3a2b",
  "secret": "9e8d7c6b-5a4f-4e3d-8c2b-1a0f9e8d7c6b",
  "creation_date": "2026-12-20T10:00:00Z"
}
```

Send it like a project key, in `Api-Key` and `Api-Secret`, to the endpoints of that logger.

## Errors

| Status | When |
|--------|------|
| 401 | No credentials |
| 403 | The logger belongs to another project, or the caller is not an owner |
