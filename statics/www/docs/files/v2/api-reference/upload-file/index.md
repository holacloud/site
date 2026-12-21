# Upload file

`PUT /v1/buckets/{bucket_id}/files/{name}` stores the body of the request as the content of the file. Uploading a name that already exists replaces its contents and keeps its `id` and `created_timestamp`.

## Authentication

Owner of the project. See [Authentication](/docs/files/v1/api-reference/).

## Path parameters

| Parameter | Description |
|-----------|-------------|
| `bucket_id` | Bucket id |
| `name` | File name, the rest of the path; can contain `/` |

The body is the raw content, not a multipart form. `mime_type` is chosen by the extension of `name`, then by the request's `Content-Type` (except `application/octet-stream`, `application/x-www-form-urlencoded` and `multipart/form-data`), then by the first bytes of the content.

## Request

```bash
curl -X PUT "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary @logo.png
```

## Response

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
| 403 | `forbidden`: not an owner of the project |
| 404 | `NotFound`: the bucket does not exist or belongs to another project |
| 500 | Storage error |
