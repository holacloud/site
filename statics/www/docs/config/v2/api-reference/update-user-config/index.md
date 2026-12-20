# Update user preferences

`PATCH /v1/config` merges a JSON object into the preferences of the session's user (JSON merge patch): the keys you send replace their values, other keys are kept, and `null` deletes a key.

## Authentication

A console session (with or without `X-Project`). API keys and workload credentials get `403 user_required`. See [Authentication](/docs/config/v1/api-reference/).

## Request

```bash
curl -X PATCH "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"theme": "dark", "sidebar": {"collapsed": true}}'
```

## Response

`200` with an empty body. To delete a key, send it as `null`:

```bash
curl -X PATCH "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"sidebar": null}'
```

## Errors

| Status | Description |
|--------|-------------|
| 400 | Malformed JSON body |
| 401 | `unauthenticated`: no valid credential |
| 403 | `user_required`: not a user session |
