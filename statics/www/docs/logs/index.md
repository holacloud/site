# InstantLogs

InstantLogs provides HTTP loggers for raw byte ingestion and streaming/filtering.

## Authentication

Requests come through Glue, which verifies the credential and forwards a signed identity. Use a project API key (`Api-Key`/`Api-Secret`) or a session with `X-Project` on any endpoint. Loggers belong to a project: any identity of the project can read them and ingest into them, and only project owners can create or delete loggers. Per-logger API keys and owners still work but are deprecated: use project API keys.

## Project Logger

Every project has a default logger, `logger-project-<project-id>`, created on demand and impossible to delete. The platform sends there the logs of the project's lambdas, its Run containers and Glue's access log, with metadata such as `source`, `level` and `request_id`. See [Project logs](/docs/platform/project-logs/).

```bash
echo "hello" | curl -X POST "https://instantlogs.hola.cloud/v1/ingest" \
  -H "Api-Key: $HOLA_API_KEY" -H "Api-Secret: $HOLA_API_SECRET" --data-binary @-
```

## API Overview

| Method | Path | Description |
|--------|------|-------------|
| GET | `/v1/project/logger` | The caller project's default logger, created if missing |
| POST | `/v1/ingest` | Append to the project logger, one event per line (`?source=`, `?level=`) |
| GET | `/v1/loggers` | The project's loggers, the project logger first |
| POST | `/v1/loggers` | Create a manual logger in the caller's project |
| GET | `/v1/loggers/{id}` | Get logger details, including owners and API keys |
| DELETE | `/v1/loggers/{id}` | Delete a logger |
| POST | `/v1/loggers/{id}/ingest` | Ingest raw request bytes, returns `{ "n": bytes }` |
| GET | `/v1/loggers/{id}/filter?regex=...` | Stream entries matching a regex |
| GET | `/v1/loggers/{id}/events` | Stream events; `follow` is enabled by flag presence |
| GET | `/v1/loggers/{id}/stats` | Get runtime stats |
| POST | `/v1/loggers/{id}/apiKeys` | Create a logger API key (deprecated) |
| DELETE | `/v1/loggers/{id}/apiKeys/{apiKey}` | Delete a logger API key (deprecated) |
| POST | `/v1/ingest/events` | Platform services only: logframe events routed by `metadata.project_id` to each project logger, returns `events` and `bytes` |
