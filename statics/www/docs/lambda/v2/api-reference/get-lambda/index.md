# Get Lambda

`GET /api/v0/lambdas/{lambda_id}` returns a lambda, with its code.

Any identity of the lambda's project can read it. See [Authentication](../).

## Path Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `lambda_id` | string | Lambda identifier |

## Example

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

```json
{
  "id": "6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b",
  "created_timestamp": 1766223000123456789,
  "owner": "user-123",
  "project_id": "project-123",
  "name": "hello",
  "language": "javascript",
  "code": "write(\"Hello, \" + (query(\"name\") || \"world\"));",
  "method": "GET",
  "path": "/api/hello"
}
```

## Errors

| Status | Body | Cause |
|--------|------|-------|
| 401 | `{"error": {"code": "unauthenticated", ...}}` | No credentials |
| 403 | `{"error": {"code": "forbidden", ...}}` | The lambda belongs to another project |
| 404 | `{"error": "Lambda '<id>' not found"}` | No lambda with that id |
