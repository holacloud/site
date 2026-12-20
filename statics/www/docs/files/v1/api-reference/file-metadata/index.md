# File headers

`HEAD /v1/buckets/{bucket_id}/files/{name}` returns the headers of a download, without the body.

## Authentication

Any identity of the project. See [Authentication](/docs/files/v1/api-reference/).

## Path parameters

| Parameter | Description |
|-----------|-------------|
| `bucket_id` | Bucket id |
| `name` | File name, the rest of the path; can contain `/` |

## Request

```bash
curl -I "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

```http
HTTP/1.1 200 OK
Accept-Ranges: bytes
Content-Length: 24576
Content-Security-Policy: sandbox
Content-Type: image/png
Etag: "9b1d4e7a2c5f8e0b3a6d9c2f5e8b1a4d7c0f3e6b9a2d5c8f1e4b7a0d3c6f9e2b"
Last-Modified: Sun, 21 Jun 2026 12:42:00 GMT
X-Content-Type-Options: nosniff
```

## Errors

| Status | Description |
|--------|-------------|
| 401 | `unauthenticated`: no valid credential |
| 404 | `NotFound`: the bucket does not exist or belongs to another project |
| 404 | `FileNotFound`: the file does not exist |
