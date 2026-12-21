# Queues

Queues (the Tailon service) are simple in-memory message queues served at `https://queues.hola.cloud`. Producers write JSON messages to a queue and consumers read them in order; each message is delivered to one reader.

## Projects

Queues belong to the project of the caller. Each project has its own namespace, so two projects can both have a `jobs` queue, and the queues of other projects answer `404`. You always use the bare queue name.

## Authentication

Use a project API key (`Api-Key` and `Api-Secret` headers), a console session with `X-Project`, or the workload credential of your lambdas and containers. Listing and inspecting queues only needs an identity of the project; creating, deleting, writing and reading (reading consumes messages) need the owner role (today every member and every project API key). See [Projects, API keys and identity](/docs/platform/identity/).

```bash
curl "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Limits

- Queues and messages live in memory: a restart of the service loses them.
- A queue holds up to 10 million pending messages; writes wait while it is full.
- Deleting queues is not implemented yet.

## API overview

| Method | Path | Description |
|--------|------|-------------|
| POST | `/v1/queues` | Create a queue |
| GET | `/v1/queues` | List the project's queue names |
| GET | `/v1/queues/{name}` | Queue length and counters |
| DELETE | `/v1/queues/{name}` | Not implemented: the queue is not deleted |
| POST | `/v1/queues/{name}:write` | Write JSON messages |
| GET | `/v1/queues/{name}:read` | Read (and remove) messages, as NDJSON |
| GET | `/v1/clients` | Readers and writers connected now |
| GET | `/me` | The identity the service sees |

See the [API reference](/docs/queues/v1/api-reference/).
