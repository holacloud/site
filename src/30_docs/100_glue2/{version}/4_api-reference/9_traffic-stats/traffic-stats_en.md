# Traffic Stats

Returns the traffic counters of the gateway per host, since Glue2 started.

## Authentication

Platform admins only: the console session of a user listed in Glue2's admin configuration. Requests without credentials get `401`; API keys and users who are not admins get `403`.

## Request

```http
GET /v0/stats
Host: glue2.hola.cloud
```

```bash
curl "https://glue2.hola.cloud/v0/stats" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## Response

One item per host, followed by the totals (`*`) and the requests that matched no host (`-noroute-`):

```json
[
  {
    "host": "my-project.hola.cloud",
    "served_requests": 154203,
    "serving_time": "32.4s",
    "latency_avg": "210µs",
    "uptime": "24h0m0s",
    "start_timestamp": "2026-12-19T10:00:00Z"
  },
  {
    "host": "*",
    "served_requests": 902114,
    "serving_time": "3m1.2s",
    "latency_avg": "200µs",
    "uptime": "24h0m0s",
    "start_timestamp": "2026-12-19T10:00:00Z"
  },
  {
    "host": "-noroute-",
    "served_requests": 311,
    "serving_time": "40ms",
    "latency_avg": "128µs",
    "uptime": "24h0m0s",
    "start_timestamp": "2026-12-19T10:00:00Z"
  }
]
```
