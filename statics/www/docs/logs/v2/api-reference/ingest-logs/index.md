# Ingest Logs

`POST /v1/loggers/{id}/ingest` appends the request body to a logger. Any identity of the logger's project can use it.

- **Manual loggers** store the body as it is, lines separated by `\n`.
- **The project logger** turns each line into an event (`?source=` and `?level=` set its metadata). [`POST /v1/ingest`](/docs/platform/project-logs/) does the same without the logger id.

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/ingest" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary $'line one\nline two\n'
```

## Response

`200 OK` with the bytes stored:

```json
{"n":18}
```

The project logger also returns the number of `events`.

## Errors

| Status | When |
|--------|------|
| 401 | No credentials |
| 403 | The logger belongs to another project, or it is banned |
