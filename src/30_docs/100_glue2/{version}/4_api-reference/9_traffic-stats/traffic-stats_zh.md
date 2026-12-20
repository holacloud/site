# 流量统计

返回自 Glue2 启动以来按 host 统计的网关流量计数器。

## 认证

仅限平台管理员：即在 Glue2 管理员配置中列出的用户的控制台会话。不带凭证的请求返回 `401`；API 密钥和非管理员用户返回 `403`。

## 请求

```http
GET /v0/stats
Host: glue2.hola.cloud
```

```bash
curl "https://glue2.hola.cloud/v0/stats" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## 响应

每个 host 一项，随后是总计（`*`）以及未匹配任何 host 的请求（`-noroute-`）：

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
