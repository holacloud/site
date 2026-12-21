# KVNode API reference

Base URL: `https://kvnode.hola.cloud`

| Method | Path | Description |
|--------|------|-------------|
| GET | [/v1/collections](/docs/kvnode/v1/api-reference/list-collections/) | List the project's collections |
| POST | [/v1/collections/{collection}](/docs/kvnode/v1/api-reference/create-collection/) | Create a collection |
| DELETE | [/v1/collections/{collection}](/docs/kvnode/v1/api-reference/delete-collection/) | Delete a collection and its keys |
| GET | [/v1/collections/{collection}/keys](/docs/kvnode/v1/api-reference/list-keys/) | List keys and values |
| GET | [/v1/collections/{collection}/keys/{key}](/docs/kvnode/v1/api-reference/get-key/) | Read a key |
| POST | [/v1/collections/{collection}/keys/{key}](/docs/kvnode/v1/api-reference/set-key/) | Write a key |
| DELETE | [/v1/collections/{collection}/keys/{key}](/docs/kvnode/v1/api-reference/delete-key/) | Delete a key |
| GET | [/healthz, /livez, /startupz, /readyz](/docs/kvnode/v1/api-reference/health-check/) | Health probes (public) |

`GET` routes also answer `HEAD`. Other methods get `405 method_not_allowed` with an `Allow` header, and unknown paths `404 not_found`.

## Authentication

The data endpoints (`/v1/collections...`) need a credential of a project, sent through Glue: a project API key (`Api-Key` and `Api-Secret` headers), a console session with `X-Project`, or a workload credential. See [Projects, API keys and identity](/docs/platform/identity/).

```bash
curl "https://kvnode.hola.cloud/v1/collections" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

- Collections belong to the project of the credential; collections of other projects are invisible (`404`).
- Reads (`GET`, `HEAD`) need any identity of the project. Writes and deletes need the owner role, which every member and project API key has today.
- The health probes are public.

## Operator endpoints

`GET /v1/status`, `GET /v1/metrics`, `GET /metrics` (Prometheus) and `POST /v1/replicate` (the replication stream between nodes) are for the operators of the service. They need KVNode's own operator tokens; project credentials get `403 forbidden`.

## Errors

Authentication, routing and project errors use the platform format:

```json
{"error": {"code": "project_required", "message": "...", "hint": "...", "docs_url": "..."}}
```

| Status | Code | Meaning |
|--------|------|---------|
| 401 | `unauthenticated` | No credential, or an invalid one |
| 403 | `project_required` | The credential has no project (a session without `X-Project`) |
| 403 | `forbidden` | Not an owner of the project, or an operator endpoint |
| 400 | `invalid_collection` | The collection name is too long for the project |
| 404 | `not_found` | No endpoint at this path |
| 405 | `method_not_allowed` | Method not supported on this path |

Data errors are `{"ok": false, "error": "<code>", "message": "..."}`:

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `invalid_json` | The body is not `{"value": <JSON>}` |
| 400 | `invalid_collection`, `invalid_key` | Invalid collection name or key |
| 400 | `invalid_precondition` | Malformed `If-Match`, `If-None-Match` or `Idempotency-Key` |
| 404 | `not_found` | The key does not exist |
| 404 | `missing_collection` | The collection does not exist |
| 409 | `idempotency_conflict` | `Idempotency-Key` reused with a different request |
| 409 | `collection_busy` | The collection has pending writes; retry the delete |
| 412 | `version_conflict` | The `If-Match` or `If-None-Match: *` precondition failed |
| 413 | `value_too_large`, `body_too_large` | Value over 1 MiB, or body over 2 MiB |
| 507 | `dataset_capacity_exceeded` | The node is full |
| 502 | `parent_unavailable` | The node could not forward the write |
| 500 | `internal_error` | Unexpected error |
