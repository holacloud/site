# Read Messages

`GET /v1/queues/{name}:read` removes messages from a queue and returns them, one per line, in the order they were written. Each message is delivered to one reader only. Needs the owner role, because reading consumes messages.

## Headers

| Header | Description |
|--------|-------------|
| `Limit` | Number of messages to read. Default `1000` |
| `Wait` | Maximum time of the whole read, like `20s`. Maximum 5 minutes. By default, no limit |

```bash
curl -N "https://queues.hola.cloud/v1/queues/jobs:read" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Limit: 2"
```

## Response

`200 OK`. Each message is sent as soon as it is read, followed by a newline:

```
{"id":1,"task":"resize"}
{"id":2,"task":"email"}
```

The request waits for new messages until it has read `Limit` of them, `Wait` expires (still `200`, maybe with no messages) or the client disconnects.

## Errors

| Status | When |
|--------|------|
| 400 `invalid_wait` | `Wait` is not a duration such as `20s` |
| 401 | No credentials |
| 403 | No project, or the caller is not an owner |
| 404 | The project has no queue with that name |
