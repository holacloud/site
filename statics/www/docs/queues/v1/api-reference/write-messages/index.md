# Write Messages

`POST /v1/queues/{name}:write` appends messages to a queue. The body is a sequence of JSON values (one per line is the convention); each value is one message. Needs the owner role.

```bash
curl -X POST "https://queues.hola.cloud/v1/queues/jobs:write" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary $'{"id":1,"task":"resize"}\n{"id":2,"task":"email"}\n'
```

## Response

`204 No Content`.

A queue holds up to 10 million pending messages; while it is full, the write waits.

## Errors

| Status | When |
|--------|------|
| 400 | A value is not valid JSON (the values before it were written) |
| 401 | No credentials |
| 403 | No project, or the caller is not an owner |
| 404 | The project has no queue with that name |
