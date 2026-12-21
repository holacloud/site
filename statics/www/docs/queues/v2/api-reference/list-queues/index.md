# List Queues

`GET /v1/queues` returns the names of the caller's project queues, in no particular order.

```bash
curl "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

```json
["jobs", "emails"]
```

A project without queues gets `[]`.
