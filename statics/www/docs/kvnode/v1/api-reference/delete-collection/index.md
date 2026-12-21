# Delete collection

`DELETE /v1/collections/{collection}`

Deletes a collection of the project with all its keys. It cannot be undone. Requires the owner role (see [Authentication](/docs/kvnode/v1/api-reference/)).

## Example

```bash
curl -X DELETE "https://kvnode.hola.cloud/v1/collections/sessions" \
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
| 409 | `collection_busy` | Writes to the collection are still pending; retry |
