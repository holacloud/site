# Getting Started

This guide creates a queue, writes messages and reads them with a project API key. Create the key in the console (**project > API keys**) and export it:

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

## 1. Create a queue

```bash
curl -X POST "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "jobs"}'
```

The response is `201 Created` with an empty body.

## 2. Write messages

The body is a sequence of JSON values, one per line:

```bash
curl -X POST "https://queues.hola.cloud/v1/queues/jobs:write" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary $'{"id":1,"task":"resize"}\n{"id":2,"task":"email"}\n'
```

The response is `204 No Content`.

## 3. Read messages

Reading removes the messages from the queue. The `Limit` header says how many to read:

```bash
curl "https://queues.hola.cloud/v1/queues/jobs:read" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Limit: 2"
```

```
{"id":1,"task":"resize"}
{"id":2,"task":"email"}
```

A read waits until it has `Limit` messages (1000 by default), so always set it.

## Next steps

- [Managing Queues](/docs/queues/v1/managing-queues/)
- [Producing and Consuming](/docs/queues/v1/producing-consuming/)
- [API Reference](/docs/queues/v1/api-reference/)
