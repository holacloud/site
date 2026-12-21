# Me

`GET /me` returns the identity the service received from Glue for the request. It needs credentials but no project.

```bash
curl "https://queues.hola.cloud/me" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

With a project API key:

```json
{
  "kind": "apikey",
  "subject": "apikey:ak-123",
  "project_id": "project-123",
  "roles": ["owner"],
  "api_key": {
    "id": "ak-123",
    "name": "ci",
    "owner_id": "user-123"
  }
}
```

| Field | Description |
|-------|-------------|
| `kind` | `user`, `apikey`, `workload` or `service` |
| `subject` | Stable id of the caller |
| `project_id` | The project the request acts on (absent for a session without `X-Project`) |
| `roles` | `owner` when there is a project |
| `user` | For sessions: `id`, `nick`, `email`, `picture` |
| `api_key` | For API keys: `id`, `name`, `owner_id` (the user that created it) |

Without credentials the response is `401 unauthenticated`.
