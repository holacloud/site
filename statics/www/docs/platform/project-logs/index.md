# Project logs

Every project has a logger in InstantLogs: `logger-<uuid>` for the project `project-<uuid>` (the project id without its `project-` prefix). The platform writes there the logs of your lambdas, of your containers and of the requests Glue serves for your project, so one place shows everything that happened in a request.

The project logger is created the first time it is used and cannot be deleted. Any identity of the project can read it and write to it. Its former id, `logger-project-<project-id>`, still works as an alias.

## What gets logged

Each event has a message and metadata. All of them have `project_id`, `source`, `level` and, when there is one, `request_id`.

| `source` | What | Metadata |
|---|---|---|
| `lambda` | `console.log/info/warn/error/debug`, uncaught exceptions (with their JavaScript stack), timeouts and compilation errors of every invocation | `resource_id` (the lambda id), `request_id`, `level` (`debug`, `info`, `warn`, `error`), `type` (`console`, `exception`, `limit`) |
| `run` | The stdout and stderr of every container | `resource_id` (the deployment id), `service`, `container`, `stream`, `level` (`info` for stdout, `error` for stderr, or the one of the line, see below), `type: container` |
| `glue` | One access log line per request to the project's hosts, and per call the project makes to the platform services with its credentials, such as `GET app.example.com /api 200 512B 3ms` | `host`, `method`, `path`, `status`, `bytes`, `duration_ms`, `remote`, `user_agent`, `request_id`, `route_project` (the project that owns the host), `level` (`error` for 5xx, `warn` for 4xx), `type: access` |

The `request_id` is the same in Glue's access log and in the logs of the lambda that served the request. In a lambda, `requestId()` (or `header("X-Request-Id")`) returns it.

A container line that is a JSON object with a `level` text (`debug`, `info`, `warn`, `error`...) gets that level. In Go, `log` writes to stderr and everything looks like an `error`; use `slog.New(slog.NewJSONHandler(os.Stderr, nil))`.

Limits:

- Lambdas: messages longer than 16 KiB are truncated, and an invocation logs at most 200 console lines (a final line says how many were dropped).
- Containers: lines longer than 16 KiB are truncated (`truncated: true`).
- Logging never slows your code down: the platform buffers the events, and drops them if the buffer fills up.
- Lambdas and services created before projects existed do not send logs.

## Reading the logs

With the [hola CLI](/docs/cli/commands/):

```bash
hola logs -f                    # follow the project logs
hola logs --source lambda --tail 50
hola logs --request-id <id>     # everything about one request
```

With the API, using a project API key:

`$HOLA_LOGGER_ID` is the id of the project logger: `logger-` plus the project id without `project-` (in a shell, `HOLA_LOGGER_ID=logger-${HOLA_PROJECT_ID#project-}`).

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$HOLA_LOGGER_ID/events?format=ndjson" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

`format` is `ndjson` (one JSON event per line) or `text`; add `follow` to keep the connection open and receive new events, and `regex=` to filter them.

## Writing your own events

`POST /v1/ingest` appends to the project logger of the caller. The body is one event per line; `?source=` and `?level=` set their metadata. The `project_id` is always the caller's project.

```bash
echo "payment received" | curl -X POST "https://instantlogs.hola.cloud/v1/ingest?source=billing&level=info" \
  -H "Api-Key: $HOLA_API_KEY" -H "Api-Secret: $HOLA_API_SECRET" --data-binary @-
```

It also accepts framed events with metadata (`Content-Type: application/x-holacloud-logframe-v1`), the format the platform services use.

## Endpoints

| Endpoint | |
|---|---|
| `GET /v1/project/logger` | The project logger of the caller, created if missing |
| `POST /v1/ingest` | Append events to the project logger |
| `GET /v1/loggers` | The project's loggers, the project logger first |
| `POST /v1/loggers` | Create another (manual) logger in the project |
| `GET /v1/loggers/{id}/events?format=ndjson\|text&follow&regex=` | Read events |
| `GET /v1/loggers/{id}/filter`, `/stats` | Filter lines, statistics |

Per-logger API keys and owners (`/v1/loggers/{id}/apiKeys`, `/owners`) still work but are deprecated: use project API keys. See the [InstantLogs documentation](/docs/logs/) for the rest of the API.
