# Delete Logger Owner

> Deprecated: access to loggers goes by project.

`DELETE /v1/loggers/{id}/owners/{ownerId}` removes a user id from the logger's `owners`. Needs the owner role. A user can not remove themselves.

```bash
curl -X DELETE "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/owners/user-456" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

`204 No Content`, also when the user was not an owner.

## Errors

| Status | When |
|--------|------|
| 401 | No credentials |
| 403 | The logger belongs to another project, or the caller is not an owner |
| 500 | The caller tried to remove themselves |
