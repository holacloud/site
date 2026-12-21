# Filter Logs

`GET /v1/loggers/{id}/filter` returns the stored lines that match every `regex` parameter, as plain text. Use it with manual loggers; for the project logger use [Stream Events](/docs/logs/v1/api-reference/stream-events/).

## Query parameters

| Parameter | Description |
|-----------|-------------|
| `regex` | Go (RE2) regular expression. Repeat it to require several. Without it, every line is returned |
| `follow` | Flag: keep the connection open and send new matching lines |

```bash
curl -G "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/filter" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-urlencode "regex=error|critical"
```

## Response

`200 OK` with the matching lines:

```
error line
critical: disk full
```

An invalid expression returns an empty body.
