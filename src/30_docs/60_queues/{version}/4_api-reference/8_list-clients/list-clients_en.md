# List Clients

`GET /v1/clients` returns the readers and writers of the caller's project that are connected now, keyed by connection id. A client exists while its `:read` or `:write` request is open.

```bash
curl "https://queues.hola.cloud/v1/clients" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

```json
{
  "0d8f3c1e-5b2a-4c7d-9e6f-1a2b3c4d5e6f": {
    "id": "0d8f3c1e-5b2a-4c7d-9e6f-1a2b3c4d5e6f",
    "queue": "jobs",
    "start": "2026-12-20T10:00:00Z",
    "IP": "10.0.0.5:51234",
    "reads": 12,
    "writes": 0
  }
}
```

| Field | Description |
|-------|-------------|
| `queue` | The queue it reads from or writes to |
| `start` | When the request started |
| `IP` | Remote address of the connection, as the service sees it |
| `reads`, `writes` | Messages read or written by this request so far |
