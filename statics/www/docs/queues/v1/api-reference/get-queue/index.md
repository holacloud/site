# Get Queue

`GET /v1/queues/{name}` returns a queue of the caller's project.

```bash
curl "https://queues.hola.cloud/v1/queues/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

```json
{"len":3,"name":"jobs","reads":10,"writes":13}
```

| Field | Description |
|-------|-------------|
| `name` | Queue name |
| `len` | Messages waiting to be read |
| `writes` | Messages written since the service started |
| `reads` | Messages read since the service started |

## Errors

| Status | When |
|--------|------|
| 401 | No credentials |
| 403 | No project |
| 404 | The project has no queue with that name |
