# Delete file

`DELETE /v1/buckets/{bucket_id}/files/{name}` deletes a file and its content.

## Authentication

Owner of the project. See [Authentication](/docs/files/v1/api-reference/).

## Path parameters

| Parameter | Description |
|-----------|-------------|
| `bucket_id` | Bucket id |
| `name` | File name, the rest of the path; can contain `/` |

## Request

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

`200` with an empty body.

## Errors

| Status | Description |
|--------|-------------|
| 401 | `unauthenticated`: no valid credential |
| 403 | `forbidden`: not an owner of the project |
| 404 | `NotFound`: the bucket does not exist or belongs to another project |
| 404 | `FileNotFound`: the file does not exist |
| 500 | Storage error |
