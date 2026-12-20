# Producing and Consuming

## Producing

`POST /v1/queues/{name}:write` takes a body with one or more JSON values (objects, strings, numbers...). Each value becomes a message. Write one compact value per line, so readers get one message per line.

```bash
curl -X POST "https://queues.hola.cloud/v1/queues/jobs:write" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary @messages.ndjson
```

The response is `204 No Content`. If a value is not valid JSON the response is `400`, and the values before it are already in the queue.

## Consuming

`GET /v1/queues/{name}:read` removes messages from the queue and sends them, one per line, in the order they were written. Each message goes to one reader only.

```bash
curl -N "https://queues.hola.cloud/v1/queues/jobs:read" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Limit: 10"
```

- `Limit` (a header, not a query parameter) is the number of messages to read; the default is 1000.
- The read waits for new messages until it has `Limit` of them, and sends each one as soon as it is read. Use `-N` with curl to see them as they arrive.
- A waiting read keeps taking messages until it reaches `Limit`, even if the client has gone away: those messages are lost. Keep `Limit` to what you will process.

## Who can write and read

Writing and reading need the owner role of the project (today every member and every project API key). Queues of other projects answer `404`.
