# Delete Logger

`DELETE /v1/loggers/{id}` deletes a manual logger, its logs and its archive. Needs the owner role. The project logger can not be deleted.

```bash
curl -X DELETE "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

`200 OK` with the deleted logger (the same fields as [Get Logger](/docs/logs/v1/api-reference/get-logger/)).

## Errors

| Status | When |
|--------|------|
| 401 | No credentials |
| 403 | The logger belongs to another project, the caller is not an owner, or it is the project logger |
