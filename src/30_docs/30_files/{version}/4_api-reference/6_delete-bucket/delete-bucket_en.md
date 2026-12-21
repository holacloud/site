# Delete bucket

`DELETE /v1/buckets/{bucket_id}` deletes a bucket. Its files are not deleted and stop being reachable: delete them first.

## Authentication

Owner of the project. See [Authentication](/docs/files/v1/api-reference/).

## Path parameters

| Parameter | Description |
|-----------|-------------|
| `bucket_id` | Bucket id |

## Request

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

The deleted bucket:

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

## Errors

| Status | Description |
|--------|-------------|
| 401 | `unauthenticated`: no valid credential |
| 403 | `forbidden`: not an owner of the project |
| 404 | `NotFound`: the bucket does not exist or belongs to another project |
| 500 | Storage error |
