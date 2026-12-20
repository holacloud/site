# Get key

`GET /v1/collections/{collection}/keys/{key}`

Reads a key. Everything after `/keys/` is the key, so it may contain `/`; percent-encode `?`, `#`, `%` and spaces. Requires a project credential (see [Authentication](/docs/kvnode/v1/api-reference/)).

## Example

```bash
curl -i "https://kvnode.hola.cloud/v1/collections/sessions/keys/user:1" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Response `200 OK` with `ETag: "4"`:

```json
{"key": "user:1", "value": {"cart": 3}, "version": 4, "updated_at": 1797760800}
```

| Field | Description |
|-------|-------------|
| `key` | The key |
| `value` | The JSON value, as written |
| `version` | Version of the key; also in `ETag` |
| `updated_at` | Unix time of the last write, in seconds |

Send `If-None-Match: "4"` to get `304 Not Modified` (no body) while the key is still at version 4.

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `invalid_key` | Empty, not UTF-8 or longer than 4096 bytes |
| 404 | `not_found` | The key or the collection does not exist |
