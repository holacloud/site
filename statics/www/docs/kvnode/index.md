# KVNode

KVNode is a key-value store for JSON values. Your project has its own **collections**; each collection holds **keys**, and each key a JSON value with a version. Every write returns a new version, which you can use for optimistic concurrency (`If-Match`) and conditional reads (`ETag`).

The API is served at `https://kvnode.hola.cloud`, through Glue, with the same credentials as the rest of the platform:

```bash
curl "https://kvnode.hola.cloud/v1/collections" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## How it works

- **Collections belong to the project** of the credential. Two projects can both have a `sessions` collection: each one only sees its own. KVNode stores them internally as `<project-id>.<collection>`, but you always use the short name.
- **Keys** are any non-empty UTF-8 string up to 4096 bytes, `/` included. **Values** are any JSON value up to 1 MiB.
- **Versions**: every key has a version that grows with each write or delete. Writes answer `{"ok": true, "seq": ..., "version": ...}` and an `ETag` header.
- **Durability**: writes go to a write-ahead log before they are acknowledged.

Reads need any identity of the project; writes and deletes need the owner role, which every member and project API key has today. See [Projects, API keys and identity](/docs/platform/identity/).

## Use cases

- Application settings and feature flags.
- Session or state storage with fast reads by key.
- Small documents updated with optimistic concurrency.

## In this section

- [Getting started](/docs/kvnode/v1/getting-started/): create a collection, write, read, list and delete keys.
- [Collections and keys](/docs/kvnode/v1/collections-and-keys/): naming rules, pagination, versions and conditional writes.
- [API reference](/docs/kvnode/v1/api-reference/): every endpoint.

## Operator endpoints

KVNode also has endpoints for whoever runs the nodes: status, metrics and the replication stream between nodes (`/v1/status`, `/v1/metrics`, `/metrics`, `/v1/replicate`). They need operator tokens and are not available to project credentials, which get `403 forbidden`.
