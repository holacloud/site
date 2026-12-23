# Lambda API Reference

Base URL: `https://lambda.hola.cloud`

## Authentication

Every endpoint except `GET /openapi` needs credentials, resolved by Glue: a project API key (`Api-Key` + `Api-Secret` headers), a console session with `X-Project: <project-id>`, or a workload credential (`Authorization: Bearer holawl1...`). The lambdas you create belong to that project. See [Projects, API keys and identity](/docs/platform/identity/).

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

A session without `X-Project` only sees the lambdas created before projects (deprecated). Any identity of the project can read and run its lambdas; creating, modifying and deleting them needs the owner role (project API keys and members have it).

The public routes of the lambdas are not part of this API: they are served on the project's hosts (see [Invoking Lambda Functions](../invoking-functions/)).

## Lambda Object

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Lambda identifier (a UUID) |
| `created_timestamp` | number | Creation time, in nanoseconds since the Unix epoch |
| `owner` | string | The user who created it (for an API key, the user who created the key) |
| `project_id` | string | The project it belongs to (empty for lambdas created before projects) |
| `name` | string | Lambda name |
| `language` | string | `javascript`, `static-html`, `static-css`, or `static-js` |
| `code` | string | Source code or static content |
| `method` | string | HTTP method of its route, or `*` for any method |
| `path` | string | HTTP path of its route, such as `/api/items/{id}` |

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | [`/api/v0/lambdas`](create-lambda/) | Create a lambda |
| GET | [`/api/v0/lambdas`](list-lambdas/) | List the project's lambdas |
| GET | [`/api/v0/lambdas/{lambda_id}`](get-lambda/) | Get a lambda by id |
| PATCH | [`/api/v0/lambdas/{lambda_id}`](modify-lambda/) | Modify a lambda |
| DELETE | [`/api/v0/lambdas/{lambda_id}`](delete-lambda/) | Delete a lambda |
| ANY | [`/api/v0/run/{lambda_id}`](run-lambda-admin/) | Run a lambda, returning its output and logs as JSON |
| ANY | [`/run/{lambda_id}`](run-lambda/) | Run a lambda, returning its response as is |
| ANY | [`/mux/{project_id}/*`](mux-router/) | Preview the project's routes (only your own lambdas) |
| GET | [`/ongoing`](ongoing/) | List the running invocations of the project's lambdas |
| GET | [`/me`](me/) | The caller's identity |
| GET | [`/openapi`](openapi/) | The OpenAPI document of the API |

## Errors

Authentication and permission errors have this body:

```json
{"error": {"code": "forbidden", "message": "lambda '6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b' not allowed", "hint": "select the project the lambda belongs to (X-Project header or a project API key)"}}
```

| Status | Code | Cause |
|--------|------|-------|
| 401 | `unauthenticated` | No credentials |
| 403 | `project_required` | An API key or workload without project |
| 403 | `forbidden` | The lambda belongs to another project, or the owner role is missing |
| 404 | | `{"error": "Lambda '<id>' not found"}` |
| 400 | `lambda_compile_error` | The code does not compile (create and modify) |
| 400 | | The code does not compile (run endpoints): `{"error": "<message>"}` |
| 502 | | The lambda could not be read or saved: `{"error": "<message>"}` |
