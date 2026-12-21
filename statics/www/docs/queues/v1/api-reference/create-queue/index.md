# Create Queue

`POST /v1/queues` creates a queue in the caller's project. Needs the owner role.

## Request body

| Field | Type | Description |
|-------|------|-------------|
| `name` | string | Queue name: not empty, without `/`, unique in the project |

```bash
curl -X POST "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "jobs"}'
```

## Response

`201 Created` with an empty body.

## Errors

| Status | When |
|--------|------|
| 400 | Invalid name (`invalid_queue_name`) or malformed JSON |
| 401 | No credentials |
| 403 | No project, or the caller is not an owner |
| 409 | The queue already exists in the project (`queue_exists`) |
