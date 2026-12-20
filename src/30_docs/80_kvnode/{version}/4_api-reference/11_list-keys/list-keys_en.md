# List keys

`GET /v1/collections/{collection}/keys`

Returns keys and their values in lexicographic order, one page at a time. Requires a project credential (see [Authentication](/docs/kvnode/v1/api-reference/)).

## Query parameters

| Parameter | Description |
|-----------|-------------|
| `prefix` | Optional. Only keys that start with it |
| `start` | Optional. First key to return (inclusive); use the `next` of the previous page |
| `limit` | Optional. 1 to 1000; other values use the default, 100 |

## Example

```bash
curl "https://kvnode.hola.cloud/v1/collections/sessions/keys?prefix=user:&limit=2" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Response `200 OK`:

```json
{
  "items": [
    {"key": "user:1", "value": {"cart": 3}, "version": 4, "updated_at": 1797760800},
    {"key": "user:2", "value": {"cart": 0}, "version": 1, "updated_at": 1797760805}
  ],
  "next": "user:3"
}
```

`next` is only present when there are more keys.

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 404 | `missing_collection` | The collection does not exist |
