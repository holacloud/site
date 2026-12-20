# Getting started

This guide creates a collection, writes a key, reads it, lists keys and deletes them.

## Prerequisites

- A project API key (console: **project > API keys**), exported as environment variables:

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

- [curl](https://curl.se/).

See [Projects, API keys and identity](/docs/platform/identity/) for sessions and workload credentials.

## 1. Create a collection

```bash
curl -X POST "https://kvnode.hola.cloud/v1/collections/settings" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"ok": true, "collection": "settings"}
```

Creating a collection that already exists is not an error. Writing a key also creates its collection if needed.

## 2. Write a key

The body is an object with a single field, `value`, that holds any JSON value:

```bash
curl -X POST "https://kvnode.hola.cloud/v1/collections/settings/keys/theme" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"value": {"mode": "dark", "font_size": 14}}'
```

```json
{"ok": true, "seq": 1, "version": 1}
```

## 3. Read it

```bash
curl "https://kvnode.hola.cloud/v1/collections/settings/keys/theme" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"key": "theme", "value": {"mode": "dark", "font_size": 14}, "version": 1, "updated_at": 1797760800}
```

`updated_at` is a Unix time in seconds. A key that does not exist answers `404`.

## 4. List keys

```bash
curl "https://kvnode.hola.cloud/v1/collections/settings/keys?limit=10" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"items": [{"key": "theme", "value": {"mode": "dark", "font_size": 14}, "version": 1, "updated_at": 1797760800}]}
```

## 5. Delete the key and the collection

```bash
curl -X DELETE "https://kvnode.hola.cloud/v1/collections/settings/keys/theme" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"ok": true, "seq": 2, "version": 2}
```

```bash
curl -X DELETE "https://kvnode.hola.cloud/v1/collections/settings" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"ok": true, "collection": "settings"}
```

## Next steps

- [Collections and keys](/docs/kvnode/v1/collections-and-keys/): pagination, versions and conditional writes.
- [API reference](/docs/kvnode/v1/api-reference/)
