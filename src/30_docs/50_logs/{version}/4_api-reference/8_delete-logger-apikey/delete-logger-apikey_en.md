# Delete Logger API Key

> Deprecated: use [project API keys](/docs/platform/identity/).

`DELETE /v1/loggers/{id}/apiKeys/{apiKey}` removes a per-logger API key. `{apiKey}` is the `key` of the pair. Needs the owner role.

```bash
curl -X DELETE "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/apiKeys/3b9f6c2e-1d4a-4f0b-9c8e-7a6d5e4f3a2b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

`204 No Content`, also when the key did not exist.

## Errors

| Status | When |
|--------|------|
| 401 | No credentials |
| 403 | The logger belongs to another project, or the caller is not an owner |
