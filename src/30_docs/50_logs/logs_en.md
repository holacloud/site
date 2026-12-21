# InstantLogs

InstantLogs stores logs in memory, so they can be tailed and filtered over HTTP as they arrive, and archives older data on disk. It is served at `https://instantlogs.hola.cloud`.

Every logger belongs to a project. There are two kinds:

| Kind | Id | What it stores | Read it with |
|------|----|----------------|--------------|
| `project` | `logger-<uuid>` (project `project-<uuid>`) | Events with metadata: the logs of your lambdas, containers and Glue requests, and what you send to `POST /v1/ingest` | `GET /v1/loggers/{id}/events` |
| `manual` | `logger-<uuid>` | Raw lines, exactly as you send them | `GET /v1/loggers/{id}/filter` |

Every project has its project logger, created on first use and impossible to delete: see [Project logs](/docs/platform/project-logs/). Create manual loggers to keep other logs apart.

## Authentication

Use a project API key (`Api-Key` and `Api-Secret` headers), or a console session with `X-Project`. Any identity of the project can read its loggers and ingest into them; creating and deleting loggers needs the owner role (today every member and every project API key). See [Projects, API keys and identity](/docs/platform/identity/).

```bash
curl "https://instantlogs.hola.cloud/v1/loggers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Storage

A logger keeps its most recent data in memory, in 10 blocks of 1 MiB. When a block is full it is compressed and archived on disk, and the oldest block leaves memory. Each logger keeps up to 1 GiB of archive (`archive_limit`); beyond that the oldest archived blocks are deleted. Reads (`/filter`, `/events`) cover the data in memory; older data is in the [archive](/docs/logs/v1/api-reference/archive/).

## API overview

| Method | Path | Description |
|--------|------|-------------|
| GET | `/v1/project/logger` | The project logger of the caller, created if missing |
| POST | `/v1/ingest` | Append events to the project logger |
| GET | `/v1/loggers` | The project's loggers, the project logger first |
| POST | `/v1/loggers` | Create a manual logger |
| GET | `/v1/loggers/{id}` | A logger, with its usage |
| DELETE | `/v1/loggers/{id}` | Delete a manual logger |
| POST | `/v1/loggers/{id}/ingest` | Append to a logger |
| GET | `/v1/loggers/{id}/filter` | Lines matching `regex`, optionally following new ones |
| GET | `/v1/loggers/{id}/events` | Events as NDJSON or text, optionally following new ones |
| GET | `/v1/loggers/{id}/stats` | Runtime statistics |
| GET | `/v1/loggers/{id}/archive` | Archived blocks |
| GET | `/v1/loggers/{id}/archive/{block}` | Download an archived block (gzip) |

Per-logger API keys and owners (`/v1/loggers/{id}/apiKeys`, `/v1/loggers/{id}/owners`) still work but are deprecated: use project API keys. See the [API reference](/docs/logs/v1/api-reference/).
