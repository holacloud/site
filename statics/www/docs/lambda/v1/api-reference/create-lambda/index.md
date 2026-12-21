# Create Lambda

`POST /api/v0/lambdas` creates a lambda in the caller's project. Its route is served on the project's hosts at once.

Needs the owner role on the project (project API keys have it). See [Authentication](../).

## Request Body

| Field | Type | Description |
|-------|------|-------------|
| `name` | string | Lambda name |
| `language` | string | `javascript` (default: any other value), `static-html`, `static-css`, or `static-js` |
| `code` | string | JavaScript source or static content |
| `method` | string | HTTP method of its route (`GET`, `POST`...), or `*` for any method |
| `path` | string | HTTP path of its route, such as `/api/items/{id}` |

No field is required, but a lambda without `method` or `path` is not served on the project's hosts. The code is not checked here: a `javascript` lambda that does not compile answers `500` on its route (`PATCH` does check it).

## Example

```bash
curl -X POST "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "hello",
    "language": "javascript",
    "method": "GET",
    "path": "/api/hello",
    "code": "write(\"Hello, \" + (query(\"name\") || \"world\"));"
  }'
```

## Response

`200` with the new lambda:

```json
{
  "id": "6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b",
  "created_timestamp": 1766223000123456789,
  "owner": "user-123",
  "project_id": "project-123",
  "name": "hello",
  "language": "javascript",
  "code": "write(\"Hello, \" + (query(\"name\") || \"world\"));",
  "method": "GET",
  "path": "/api/hello"
}
```

## Errors

| Status | Code | Cause |
|--------|------|-------|
| 401 | `unauthenticated` | No credentials |
| 403 | `project_required` | An API key or workload without project |
| 403 | `forbidden` | The caller does not have the owner role on the project |
