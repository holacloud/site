# Collections and keys

## Collections

A collection is a set of keys of your project. Its name starts with a letter or a digit and may contain letters, digits, `_`, `-` and `.`. KVNode stores it as `<project-id>.<name>` with at most 128 characters in total, so with the usual project ids the name can have about 80 characters; longer names get `400 invalid_collection`.

| Operation | Request |
|---|---|
| Create (idempotent) | `POST /v1/collections/{collection}` |
| List the project's collections | `GET /v1/collections` |
| Delete with all its keys | `DELETE /v1/collections/{collection}` |

```bash
curl "https://kvnode.hola.cloud/v1/collections" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"collections": ["sessions", "settings"]}
```

Writing a key in a collection that does not exist creates it. Deleting a collection cannot be undone; while writes to it are still pending it answers `409 collection_busy`.

## Keys

Everything after `/keys/` in the path is the key: any non-empty UTF-8 string up to 4096 bytes. Keys may contain `/` (`users/42/profile`). Percent-encode characters that have a meaning in URLs, such as `?`, `#`, `%` or spaces.

Values are any JSON value up to 1 MiB: objects, arrays, strings, numbers, booleans or `null`. The write body must be exactly `{"value": ...}`; other fields are rejected with `400 invalid_json`.

## Listing and pagination

`GET /v1/collections/{collection}/keys` returns keys in lexicographic order, with their values:

| Parameter | Description |
|---|---|
| `prefix` | Only keys that start with it |
| `start` | Start at this key (inclusive) |
| `limit` | Page size, 1 to 1000 (default 100) |

When there are more keys, the response has `next`: send it as `start` to get the next page.

```bash
curl "https://kvnode.hola.cloud/v1/collections/sessions/keys?prefix=user:&limit=2" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{
  "items": [
    {"key": "user:1", "value": {"cart": 3}, "version": 4, "updated_at": 1797760800},
    {"key": "user:2", "value": {"cart": 0}, "version": 1, "updated_at": 1797760805}
  ],
  "next": "user:3"
}
```

## Versions and conditional requests

Every write and delete returns the new `version` of the key, also as an `ETag` header (`"4"`). Reads return the current version in the body and in `ETag`.

| Header | On | Effect |
|---|---|---|
| `If-Match: "4"` | write, delete | Applies only if the key is at version 4; otherwise `412 version_conflict` |
| `If-None-Match: *` | write | Creates the key only if it does not exist; otherwise `412 version_conflict` |
| `If-None-Match: "4"` | read | `304 Not Modified` if the key is still at version 4 |
| `Idempotency-Key: <id>` | write, delete | If the last write of the key carried the same id and body, KVNode returns its result instead of writing again (safe retries); the same id with a different body gets `409 idempotency_conflict` |

Example: update a key only if nobody changed it since you read it:

```bash
curl -X POST "https://kvnode.hola.cloud/v1/collections/sessions/keys/user:1" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -H 'If-Match: "4"' \
  -d '{"value": {"cart": 4}}'
```

`seq` in write responses is the position of the write in the collection's log; it only matters to compare writes of the same collection.
