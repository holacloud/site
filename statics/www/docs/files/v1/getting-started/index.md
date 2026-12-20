# Getting started

This guide creates a bucket, uploads a file, lists and downloads it, and cleans up. You need a project API key: create one in the console (**project > API keys**) and keep it in two environment variables.

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

## 1. Create a bucket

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

The `id` is generated; use it in the next requests. The bucket belongs to the project of the API key, and `owners` holds the user who created the key.

## 2. Upload a file

The body of the `PUT` is the content of the file, and the path after `/files/` is its name.

```bash
curl -X PUT "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/hello.txt" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: text/plain" \
  --data-binary "Hello, HolaCloud Files!"
```

```json
{
  "id": "file-9f0b7b3c-1d2e-4a5f-8b9c-0123456789ab",
  "uuid": "9f0b7b3c-1d2e-4a5f-8b9c-0123456789ab",
  "project_id": "project-123",
  "created_timestamp": 1782045660000000000,
  "updated_timestamp": 1782045660000000000,
  "owners": ["user-123"],
  "status": "available",
  "size": 23,
  "name": "hello.txt",
  "bucket": "bucket-550e8400-e29b-41d4-a716-446655440000",
  "hash_md5": "6b2777fd4d4a919c51e742941ebc9fde",
  "hash_sha256": "bfc39ccbd19f084a41654cf183199d820c49e33556fa549108dd6c299fa1b957",
  "mime_type": "text/plain; charset=utf-8"
}
```

## 3. List the files

The path after `/list/` is a prefix; `/list/` alone lists every file of the bucket.

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/list/" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
[
  {
    "bucket": "bucket-550e8400-e29b-41d4-a716-446655440000",
    "created_timestamp": 1782045660000000000,
    "hash_md5": "6b2777fd4d4a919c51e742941ebc9fde",
    "hash_sha256": "bfc39ccbd19f084a41654cf183199d820c49e33556fa549108dd6c299fa1b957",
    "id": "file-9f0b7b3c-1d2e-4a5f-8b9c-0123456789ab",
    "mime_type": "text/plain; charset=utf-8",
    "name": "hello.txt",
    "owners": ["user-123"],
    "project_id": "project-123",
    "size": 23,
    "status": "available",
    "updated_timestamp": 1782045660000000000
  }
]
```

## 4. Download the file

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/hello.txt" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```
Hello, HolaCloud Files!
```

## 5. Clean up

Delete the file, then the bucket (deleting a bucket does not delete its files):

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/hello.txt" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Next steps

- [Managing buckets](/docs/files/v1/managing-buckets/) and [Working with files](/docs/files/v1/working-with-files/).
- Publish a bucket as a website on your own host: [Routing and static sites](/docs/platform/routing/).
- The [API reference](/docs/files/v1/api-reference/).
