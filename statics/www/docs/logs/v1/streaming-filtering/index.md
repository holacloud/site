# Streaming and Filtering

Reads start at the oldest data kept in memory (see [Storage](/docs/logs/)) and end when they reach the newest one. Add `follow` (a flag, no value needed) to keep the connection open and receive new data as it arrives.

## Manual loggers: `/filter`

`GET /v1/loggers/{id}/filter` returns the stored lines that match every `regex` parameter (Go [RE2 syntax](https://github.com/google/re2/wiki/Syntax)). Without `regex` it returns everything.

```bash
curl -G "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/filter" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-urlencode "regex=error|critical"
```

Repeat `regex` to require several expressions, and add `follow` to tail the logger:

```bash
curl -N "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/filter?regex=error&regex=payment&follow" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## The project logger: `/events`

The project logger stores events with metadata. `GET /v1/loggers/{id}/events` returns them with `format=ndjson` (the default: one JSON object per line, the metadata plus `message`) or `format=text` (`<recv_ts> <source> <level> <message>`). `regex` matches the message.

`$HOLA_LOGGER_ID` is the id of the project logger: `logger-` plus the project id without `project-` (in a shell, `HOLA_LOGGER_ID=logger-${HOLA_PROJECT_ID#project-}`).

```bash
curl -N "https://instantlogs.hola.cloud/v1/loggers/$HOLA_LOGGER_ID/events?format=text&regex=timeout&follow" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```
2026-12-20T10:15:02.123456Z lambda error timeout after 10s
```

`/events` only reads loggers that store events; use `/filter` for manual loggers.

## Older data

Data that has left memory is in the logger's archive: list it with `GET /v1/loggers/{id}/archive` and download a block with `GET /v1/loggers/{id}/archive/{block}`. See [Archive](/docs/logs/v1/api-reference/archive/).
