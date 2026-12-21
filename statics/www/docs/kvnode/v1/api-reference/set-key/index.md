# Set key

`POST /v1/collections/{collection}/keys/{key}`

Creates or replaces the value of a key. The collection is created if it does not exist. Requires the owner role (see [Authentication](/docs/kvnode/v1/api-reference/)).

## Body

Exactly one JSON object with one field:

| Field | Type | Description |
|-------|------|-------------|
| `value` | any JSON | Required. Up to 1 MiB |

## Headers

| Header | Description |
|--------|-------------|
| `If-Match: "<version>"` | Optional. Write only if the key is at that version |
| `If-None-Match: *` | Optional. Write only if the key does not exist |
| `Idempotency-Key` | Optional. Makes retries safe (see [Collections and keys](/docs/kvnode/v1/collections-and-keys/)) |

## Example

```bash
curl -X POST "https://kvnode.hola.cloud/v1/collections/sessions/keys/user:1" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"value": {"cart": 3}}'
```

Response `200 OK`, with the new version also in the `ETag` header:

```json
{"ok": true, "seq": 8, "version": 4}
```

`version` is the new version of the key; `seq` is the position of the write in the collection's log.

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `invalid_json` | Missing `value`, extra fields or invalid JSON |
| 400 | `invalid_key` | Empty, not UTF-8 or longer than 4096 bytes |
| 400 | `invalid_precondition` | Malformed precondition headers |
| 409 | `idempotency_conflict` | `Idempotency-Key` reused with a different request |
| 412 | `version_conflict` | The precondition failed |
| 413 | `value_too_large` | The value is larger than 1 MiB |
| 507 | `dataset_capacity_exceeded` | The node is full |
