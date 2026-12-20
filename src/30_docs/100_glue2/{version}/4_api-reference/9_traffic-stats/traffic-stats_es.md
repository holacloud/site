# Estadísticas de tráfico

Devuelve los contadores de tráfico de la puerta de enlace por host, desde que arrancó Glue2.

## Autenticación

Solo administradores de la plataforma: la sesión de la consola de un usuario incluido en la configuración de administradores de Glue2. Las peticiones sin credenciales reciben `401`; las API keys y los usuarios que no son administradores reciben `403`.

## Petición

```http
GET /v0/stats
Host: glue2.hola.cloud
```

```bash
curl "https://glue2.hola.cloud/v0/stats" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## Respuesta

Un elemento por host, seguido de los totales (`*`) y de las peticiones que no coincidieron con ningún host (`-noroute-`):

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
