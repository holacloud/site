# InstantLogs API Reference

Base URL: `https://instantlogs.hola.cloud`

## Authentication

Send the headers of a project API key, `Api-Key` and `Api-Secret`, or use a console session with `X-Project: <project-id>`. Code running on HolaCloud can use its workload credential (`Authorization: Bearer ...`). See [Projects, API keys and identity](/docs/platform/identity/).

```bash
curl "https://instantlogs.hola.cloud/v1/loggers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Loggers belong to the project of the identity that created them:

- Any identity of the project can list and read its loggers and ingest into them.
- Creating and deleting loggers, and managing their deprecated API keys and owners, needs the owner role (today every member and every project API key).
- Loggers created before projects have no `project_id`: they stay available to the users in their `owners`, with a session and without `X-Project`.

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/v1/project/logger` | The caller's [project logger](/docs/platform/project-logs/), created if missing |
| POST | `/v1/ingest` | Append events to the [project logger](/docs/platform/project-logs/) |
| GET | `/v1/loggers` | [List loggers](/docs/logs/v1/api-reference/list-loggers/) |
| POST | `/v1/loggers` | [Create a logger](/docs/logs/v1/api-reference/create-logger/) |
| GET | `/v1/loggers/{id}` | [Get a logger](/docs/logs/v1/api-reference/get-logger/) |
| DELETE | `/v1/loggers/{id}` | [Delete a logger](/docs/logs/v1/api-reference/delete-logger/) |
| POST | `/v1/loggers/{id}/ingest` | [Ingest logs](/docs/logs/v1/api-reference/ingest-logs/) |
| GET | `/v1/loggers/{id}/filter` | [Filter lines](/docs/logs/v1/api-reference/filter-logs/) |
| GET | `/v1/loggers/{id}/events` | [Stream events](/docs/logs/v1/api-reference/stream-events/) |
| GET | `/v1/loggers/{id}/stats` | [Logger statistics](/docs/logs/v1/api-reference/logger-stats/) |
| GET | `/v1/loggers/{id}/archive` | [List archived blocks](/docs/logs/v1/api-reference/archive/) |
| GET | `/v1/loggers/{id}/archive/{block}` | [Download an archived block](/docs/logs/v1/api-reference/archive/) |
| POST | `/v1/loggers/{id}/apiKeys` | [Create a logger API key](/docs/logs/v1/api-reference/create-logger-apikey/) (deprecated) |
| DELETE | `/v1/loggers/{id}/apiKeys/{apiKey}` | [Delete a logger API key](/docs/logs/v1/api-reference/delete-logger-apikey/) (deprecated) |
| POST | `/v1/loggers/{id}/owners` | [Add an owner](/docs/logs/v1/api-reference/add-owner/) (deprecated) |
| DELETE | `/v1/loggers/{id}/owners/{ownerId}` | [Remove an owner](/docs/logs/v1/api-reference/delete-owner/) (deprecated) |

`GET /release` (the version) and `GET /openapi.json` (the OpenAPI spec) are public. `POST /v1/ingest/events` and `/v1/xadmin/...` are reserved to the platform.

## Errors

Authentication and permission errors have this body:

```json
{
  "error": {
    "code": "project_required",
    "message": "this endpoint acts on a project and none was selected",
    "hint": "use a project API key, or send the X-Project header with a project you belong to"
  }
}
```

| Status | `code` | When |
|--------|--------|------|
| 401 | `unauthenticated` | No credentials |
| 403 | `project_required` | A session without `X-Project` |
| 403 | `forbidden` | The logger belongs to another project, or the action needs the owner role |
| 403 | `logger_banned` | The logger was banned by the platform: only `GET /v1/loggers/{id}` works |

An unknown logger id answers `500` with a message ending in `not found`.
