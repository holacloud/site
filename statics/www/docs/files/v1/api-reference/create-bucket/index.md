# Create bucket

`POST /v1/buckets` creates a bucket in the caller's project.

## Authentication

Owner of the project. See [Authentication](/docs/files/v1/api-reference/).

## Request body

| Field | Type | Description |
|-------|------|-------------|
| `name` | string | Optional. Letters, digits, `_` and `-`, up to 64 characters; trimmed. Without a name, the `id` is used. |
| `description` | string | Optional, up to 4096 characters. |

An invalid `name` or `description` is rejected, today with status `500`.

## Request

```bash
curl -X POST "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "assets", "description": "Static assets of my app"}'
```

## Response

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
| 403 | `project_required`: the credential has no project |
| 403 | `forbidden`: not an owner of the project |
| 500 | Storage error |
