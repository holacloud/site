# Delete key

`DELETE /v1/collections/{collection}/keys/{key}`

Deletes a key. The key keeps its version history: the delete gets a new version, and a later write continues from it. Requires the owner role (see [Authentication](/docs/kvnode/v1/api-reference/)).

## Headers

| Header | Description |
|--------|-------------|
| `If-Match: "<version>"` | Optional. Delete only if the key is at that version |
| `Idempotency-Key` | Optional. Makes retries safe (see [Collections and keys](/docs/kvnode/v1/collections-and-keys/)) |

## Example

```bash
curl -X DELETE "https://kvnode.hola.cloud/v1/collections/sessions/keys/user:1" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Response `200 OK`, with the new version also in the `ETag` header:

```json
{"ok": true, "seq": 9, "version": 5}
```

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `invalid_precondition` | Malformed `If-Match` or `Idempotency-Key` |
| 409 | `idempotency_conflict` | `Idempotency-Key` reused with a different request |
| 412 | `version_conflict` | The key is not at the `If-Match` version |
