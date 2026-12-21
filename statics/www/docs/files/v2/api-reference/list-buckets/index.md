# List buckets

`GET /v1/buckets` returns the buckets of the caller's project. `created_h` is `created_timestamp` as a date.

## Authentication

Any identity of the project. See [Authentication](/docs/files/v1/api-reference/).

## Request

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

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

## Errors

| Status | Description |
|--------|-------------|
| 401 | `unauthenticated`: no valid credential |
| 403 | `project_required`: the credential has no project |
| 500 | Storage error |
