# Get Current Identity

`GET /me` returns the identity of the caller, as Glue verified it.

## Example

```bash
curl "https://lambda.hola.cloud/me" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "X-Project: project-123"
```

## Response

For a user session with `X-Project: project-123`:

```json
{
  "id": "user-123",
  "nick": "ana",
  "picture": "https://example.com/ana.png",
  "email": "ana@example.com",
  "kind": "user",
  "project_id": "project-123"
}
```

| Field | Description |
|-------|-------------|
| `id` | The user id; for an API key or a workload, its subject (`apikey:<id>`, `workload:lambda:<id>`) |
| `nick`, `picture`, `email` | The user's profile; empty for API keys and workloads |
| `kind` | `user`, `apikey`, `workload` or `service` |
| `project_id` | The project the request acts on (empty for a session without `X-Project`) |

## Errors

| Status | Cause |
|--------|-------|
| 401 | No credentials (empty body) |
