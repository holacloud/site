# Add Logger Owner

> Deprecated: access to loggers goes by project. Add people to the project instead.

`POST /v1/loggers/{id}/owners` adds a user id to the logger's `owners`. Owners only grant access to loggers created before projects (without `project_id`); in a project's logger the list is informative. Needs the owner role.

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/owners" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"user_id": "user-456"}'
```

## Response

`204 No Content`, also when the user was already an owner.

## Errors

| Status | When |
|--------|------|
| 401 | No credentials |
| 403 | The logger belongs to another project, or the caller is not an owner |
