# List files

`GET /v1/buckets/{bucket_id}/list/{prefix}` returns the files of a bucket whose name starts with `prefix`. `/list/` returns all of them.

## Authentication

Any identity of the project. See [Authentication](/docs/files/v1/api-reference/).

## Path parameters

| Parameter | Description |
|-----------|-------------|
| `bucket_id` | Bucket id |

## Request

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/list/img/" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

```json
[
  {
    "bucket": "bucket-550e8400-e29b-41d4-a716-446655440000",
    "created_timestamp": 1782045720000000000,
    "hash_md5": "3f2a9c0d7b1e4f6a8c5d2e9b0a7f1c34",
    "hash_sha256": "9b1d4e7a2c5f8e0b3a6d9c2f5e8b1a4d7c0f3e6b9a2d5c8f1e4b7a0d3c6f9e2b",
    "id": "file-2c7e5a1b-8d4f-4e3a-9b6c-5d8e7f9a0b1c",
    "mime_type": "image/png",
    "name": "img/logo.png",
    "owners": ["user-123"],
    "project_id": "project-123",
    "size": 24576,
    "status": "available",
    "updated_timestamp": 1782045720000000000
  }
]
```

## Errors

| Status | Description |
|--------|-------------|
| 401 | `unauthenticated`: no valid credential |
| 404 | `NotFound`: the bucket does not exist or belongs to another project |
| 500 | Storage error |
