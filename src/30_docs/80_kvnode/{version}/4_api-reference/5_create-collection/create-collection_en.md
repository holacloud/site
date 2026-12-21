# Create collection

`POST /v1/collections/{collection}`

Creates a collection in the project. It is idempotent: an existing collection is not an error. Writing a key also creates its collection, so this call is optional. Requires the owner role (see [Authentication](/docs/kvnode/v1/api-reference/)).

The name starts with a letter or digit and contains letters, digits, `_`, `-` or `.`; with the project id it must fit in 128 characters (see [Collections and keys](/docs/kvnode/v1/collections-and-keys/)).

## Example

```bash
curl -X POST "https://kvnode.hola.cloud/v1/collections/sessions" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Response `200 OK`:

```json
{"ok": true, "collection": "sessions"}
```

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `invalid_collection` | Invalid or too long name |
| 507 | `dataset_capacity_exceeded` | The node cannot hold more collections |
