# Get user preferences

`GET /v1/config` returns the preferences object of the session's user, `{}` if nothing was stored yet. It is the same object in every project.

## Authentication

A console session (with or without `X-Project`). API keys and workload credentials get `403 user_required`. See [Authentication](/docs/config/v1/api-reference/).

## Request

```bash
curl "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## Response

```json
{
  "sidebar": {"collapsed": true},
  "theme": "dark"
}
```

## Errors

| Status | Description |
|--------|-------------|
| 401 | `unauthenticated`: no valid credential |
| 403 | `user_required`: not a user session |
