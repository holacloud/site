# Managing buckets

A bucket groups files and belongs to the project of the credential that creates it. Buckets can be created, listed, read and deleted; they cannot be renamed yet (`PATCH /v1/buckets/{bucket_id}` is registered but does nothing).

## Create a bucket

```bash
curl -X POST "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "assets", "description": "Static assets of my app"}'
```

```json
{
  "id": "bucket-550e8400-e29b-41d4-a716-446655440000",
  "project_id": "project-123",
  "created_timestamp": 1782045600000000000,
  "owners": ["user-123"],
  "name": "assets",
  "description": "Static assets of my app"
}
```

- `name` is optional and trimmed: letters, digits, `_` and `-`, up to 64 characters. Without a name, the bucket's `id` is used as its name.
- `description` is optional, up to 4096 characters.
- An invalid `name` or `description` is rejected (today with status `500` and the reason in `error.message`).
- Creating needs the owner role in the project (`403 forbidden`); a credential without a project gets `403 project_required`.

## List buckets

Returns the buckets of the caller's project; `created_h` is `created_timestamp` as a date.

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
[
  {
    "created_h": "2026-06-21T12:40:00Z",
    "created_timestamp": 1782045600000000000,
    "description": "Static assets of my app",
    "id": "bucket-550e8400-e29b-41d4-a716-446655440000",
    "name": "assets",
    "owners": ["user-123"],
    "project_id": "project-123"
  }
]
```

## Get a bucket

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{
  "id": "bucket-550e8400-e29b-41d4-a716-446655440000",
  "project_id": "project-123",
  "created_timestamp": 1782045600000000000,
  "owners": ["user-123"],
  "name": "assets",
  "description": "Static assets of my app"
}
```

A bucket that does not exist, or belongs to another project, answers `404`.

## Delete a bucket

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

The response is the deleted bucket. Only the bucket is deleted: its files are not, and they stop being reachable. Delete the files first.

## Publish a bucket as a website

A bucket can be served as a website on a host of the project (your free subdomain or your own domain) with a `static` router, which also supports single page applications. Glue reads the bucket with a read-only identity, so the site can never modify it. See [Routing and static sites](/docs/platform/routing/).
