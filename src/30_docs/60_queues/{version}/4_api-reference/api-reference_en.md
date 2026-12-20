# Queues API Reference

Base URL: `https://queues.hola.cloud`

## Authentication

Send the headers of a project API key, `Api-Key` and `Api-Secret`, or use a console session with `X-Project: <project-id>`. Code running on HolaCloud can use its workload credential (`Authorization: Bearer ...`). See [Projects, API keys and identity](/docs/platform/identity/).

```bash
curl "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Every `/v1` endpoint acts on the caller's project, and queue names are only unique within a project. Listing and inspecting queues and clients needs an identity of the project; creating, deleting, writing and reading need the owner role (today every member and every project API key).

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/v1/queues` | [Create a queue](/docs/queues/v1/api-reference/create-queue/) |
| GET | `/v1/queues` | [List queues](/docs/queues/v1/api-reference/list-queues/) |
| GET | `/v1/queues/{name}` | [Get a queue](/docs/queues/v1/api-reference/get-queue/) |
| DELETE | `/v1/queues/{name}` | [Delete a queue](/docs/queues/v1/api-reference/delete-queue/) (not implemented) |
| POST | `/v1/queues/{name}:write` | [Write messages](/docs/queues/v1/api-reference/write-messages/) |
| GET | `/v1/queues/{name}:read` | [Read messages](/docs/queues/v1/api-reference/read-messages/) |
| GET | `/v1/clients` | [List clients](/docs/queues/v1/api-reference/list-clients/) |
| GET | `/me` | [The caller's identity](/docs/queues/v1/api-reference/me/) |
| GET | `/release` | [Service version](/docs/queues/v1/api-reference/release/) (public) |
| GET | `/openapi.json` | [OpenAPI spec](/docs/queues/v1/api-reference/openapi/) (public) |

## Errors

Authentication, permission and validation errors have this body:

```json
{
  "error": {
    "code": "forbidden",
    "message": "only owners of the project can modify or consume its queues",
    "docs_url": "https://hola.cloud/docs/projects"
  }
}
```

| Status | `code` | When |
|--------|--------|------|
| 400 | `invalid_queue_name` | Empty name, or a name with `/` |
| 401 | `unauthenticated` | No credentials |
| 403 | `project_required` | A session without `X-Project` |
| 403 | `forbidden` | The action needs the owner role |
| 409 | `queue_exists` | The project already has a queue with that name |

An unknown queue answers `404` with `{"error": {"message": "queue 'jobs' does not exist", ...}}`.
