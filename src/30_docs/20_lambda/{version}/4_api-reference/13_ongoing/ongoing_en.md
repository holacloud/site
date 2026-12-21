# List Ongoing Invocations

`GET /ongoing` returns the invocations of the project's lambdas that are running right now, indexed by an invocation id. The code of the lambdas is never included.

Any identity of the project can call it. See [Authentication](../).

## Example

```bash
curl "https://lambda.hola.cloud/ongoing" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

```json
{
  "3c4d5e6f-7a8b-4c9d-8e0f-1a2b3c4d5e6f": {
    "Lambda": {
      "id": "6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b",
      "name": "hello",
      "project_id": "project-123",
      "method": "GET",
      "path": "/api/hello"
    },
    "Timestamp": "2026-12-20T10:30:00.123456789Z"
  }
}
```

`{}` when nothing is running. `Timestamp` is when the invocation started.

## Errors

| Status | Code | Cause |
|--------|------|-------|
| 401 | `unauthenticated` | No credentials |
