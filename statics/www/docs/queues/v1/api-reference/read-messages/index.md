# Read Messages

`GET /v1/queues/{name}:read` removes messages from a queue and returns them, one per line, in the order they were written. Each message is delivered to one reader only. Needs the owner role, because reading consumes messages.

## Headers

| Header | Description |
|--------|-------------|
| `Limit` | Number of messages to read. Default `1000` |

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

The request waits for new messages until it has read `Limit` of them. A waiting read keeps taking messages until then even if the client has disconnected, and those messages are lost: set `Limit` to what you will process.

## Errors

| Status | When |
|--------|------|
| 401 | No credentials |
| 403 | No project, or the caller is not an owner |
| 404 | The project has no queue with that name |
