# Working with files

A file is addressed by its name after `/files/`. Names can contain `/` (`img/logo.png`), but there are no real directories: listing filters the names by the prefix after `/list/`. Names are URL-decoded, so `my%20file.txt` is `my file.txt`.

Any identity of the project can download and list files; uploading and deleting needs the owner role (`403 forbidden`).

## Upload a file

The body is stored as is (it is not a multipart form):

```bash
curl -X PUT "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary @logo.png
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

- Uploading a name that already exists replaces its contents and keeps its `id` and `created_timestamp`. Readers get the old or the new version, never a mix.
- `mime_type` is chosen by the extension, then by the `Content-Type` of the request (except `application/octet-stream`, `application/x-www-form-urlencoded` and `multipart/form-data`), then by the first bytes of the content.

## Download a file

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -o logo.png
```

The response carries `Content-Type` (by extension, else the stored `mime_type`), `Content-Length`, `ETag` (the SHA-256 of the content) and `Last-Modified`, plus `Content-Security-Policy: sandbox` and `X-Content-Type-Options: nosniff`. Conditional requests answer `304` and `Range` requests `206`:

```bash
curl -i "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H 'If-None-Match: "9b1d4e7a2c5f8e0b3a6d9c2f5e8b1a4d7c0f3e6b9a2d5c8f1e4b7a0d3c6f9e2b"'
```

## Get the metadata of a file

`?metadata` returns the file object instead of its content:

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

`HEAD` returns the headers of a download without the body:

```bash
curl -I "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## List files

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/list/img/" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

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

## Delete a file

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

The response is `200` with an empty body; a file that does not exist answers `404`.

To serve the files of a bucket as a website, see [Routing and static sites](/docs/platform/routing/).
