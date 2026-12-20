# Ingesting Logs

## Into a manual logger

`POST /v1/loggers/{id}/ingest` stores the request body as it is. Lines are separated by `\n`; send as many as you want in one request.

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/ingest" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary @app.log
```

The response is the number of bytes stored:

```json
{"n":18}
```

Use `--data-binary` (not `-d`), so curl keeps the line breaks.

## Into the project logger

`POST /v1/ingest` appends to the project logger of the caller: each line becomes an event, with `?source=` and `?level=` as its metadata, and the platform adds `project_id`, `logger_id`, `recv_ts` and `request_id`. See [Project logs](/docs/platform/project-logs/) for the details and the framed format with your own metadata.

```bash
echo "payment received" | curl -X POST "https://instantlogs.hola.cloud/v1/ingest?source=billing&level=info" \
  -H "Api-Key: $HOLA_API_KEY" -H "Api-Secret: $HOLA_API_SECRET" --data-binary @-
```

Sending lines to `POST /v1/loggers/logger-project-<project-id>/ingest` does the same.

## Who can ingest

Any identity of the logger's project: a project API key, a member's session with `X-Project`, or the code of the project's lambdas and containers. Loggers of other projects answer `403`.

`POST /v1/ingest/events` is reserved to the platform services; projects get `403`.
