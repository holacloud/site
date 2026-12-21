# Download file

`GET /v1/buckets/{bucket_id}/files/{name}` returns the content of a file, or its metadata with `?metadata`.

## Authentication

Any identity of the project. See [Authentication](/docs/files/v1/api-reference/).

## Path parameters

| Parameter | Description |
|-----------|-------------|
| `bucket_id` | Bucket id |
| `name` | File name, the rest of the path; can contain `/` |

## Request

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -o logo.png
```

## Response

The body is the content of the file, with `Content-Type` (by extension, else the stored `mime_type`), `Content-Length`, `ETag` (the SHA-256 of the content), `Last-Modified`, `Content-Security-Policy: sandbox` and `X-Content-Type-Options: nosniff`. `If-None-Match` and `If-Modified-Since` answer `304`; `Range` answers `206`.

With `?metadata`, the response is the file object:

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png?metadata" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{
  "id": "file-2c7e5a1b-8d4f-4e3a-9b6c-5d8e7f9a0b1c",
  "uuid": "2c7e5a1b-8d4f-4e3a-9b6c-5d8e7f9a0b1c",
  "project_id": "project-123",
  "created_timestamp": 1782045720000000000,
  "updated_timestamp": 1782045720000000000,
  "owners": ["user-123"],
  "status": "available",
  "size": 24576,
  "name": "img/logo.png",
  "bucket": "bucket-550e8400-e29b-41d4-a716-446655440000",
  "hash_md5": "3f2a9c0d7b1e4f6a8c5d2e9b0a7f1c34",
  "hash_sha256": "9b1d4e7a2c5f8e0b3a6d9c2f5e8b1a4d7c0f3e6b9a2d5c8f1e4b7a0d3c6f9e2b",
  "mime_type": "image/png"
}
```

## Errors

| Status | Description |
|--------|-------------|
| 401 | `unauthenticated`: no valid credential |
| 404 | `NotFound`: the bucket does not exist or belongs to another project |
| 404 | `FileNotFound`: the file does not exist |
| 500 | Storage error |
