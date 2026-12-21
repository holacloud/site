# Managing Queues

## Create

`POST /v1/queues` with a `name`. The name can not be empty or contain `/`, and it is unique within the project (`409 queue_exists` otherwise). Other projects can use the same name.

```bash
curl -X POST "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "jobs"}'
```

## List

`GET /v1/queues` returns the names of the project's queues:

```bash
curl "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
["jobs", "emails"]
```

## Inspect

`GET /v1/queues/{name}` returns the pending messages (`len`) and how many were written and read since the service started:

```bash
curl "https://queues.hola.cloud/v1/queues/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"len":3,"name":"jobs","reads":10,"writes":13}
```

`GET /v1/clients` lists the readers and writers connected right now. See [List Clients](/docs/queues/v1/api-reference/list-clients/).

## Delete

Deleting is not implemented yet: `DELETE /v1/queues/{name}` answers `200` but the queue stays. Queues disappear when the service restarts.
