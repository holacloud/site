# Stream Events

`GET /v1/loggers/{id}/events` returns the events of a logger that stores events, such as the [project logger](/docs/platform/project-logs/). For manual loggers use [Filter Logs](/docs/logs/v1/api-reference/filter-logs/).

## Query parameters

| Parameter | Description |
|-----------|-------------|
| `format` | `ndjson` (default) or `text` |
| `regex` | Go (RE2) regular expression on the message. Repeat it to require several |
| `follow` | Flag: keep the connection open and send new events |

`$HOLA_LOGGER_ID` is the id of the project logger: `logger-` plus the project id without `project-` (in a shell, `HOLA_LOGGER_ID=logger-${HOLA_PROJECT_ID#project-}`).

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$HOLA_LOGGER_ID/events?format=ndjson" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

With `ndjson` (`application/x-ndjson`), one object per event: its metadata plus `message`.

```
{"level":"info","logger_id":"logger-123","message":"payment received","project_id":"project-123","recv_ts":"2026-12-20T10:15:02.123456Z","request_id":"9f1c2d3e","source":"billing"}
```

With `text`, one line per event: `<recv_ts> <source> <level> <message>`.

```
2026-12-20T10:15:02.123456Z billing info payment received
```

## Errors

| Status | When |
|--------|------|
| 400 | Invalid `regex` or unsupported `format` |
| 401 | No credentials |
| 403 | The logger belongs to another project, or it is banned |
