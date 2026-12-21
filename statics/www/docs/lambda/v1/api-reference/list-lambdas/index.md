# List Lambdas

`GET /api/v0/lambdas` lists the lambdas of the caller's project, without their code. There is no pagination.

A session without `X-Project` gets the caller's lambdas created before projects (deprecated). See [Authentication](../).

## Example

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

```json
[
  {"id": "6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b", "name": "hello", "method": "GET", "path": "/api/hello"},
  {"id": "0d9e8f7a-6b5c-4d3e-2f1a-0b9c8d7e6f5a", "name": "calc", "method": "POST", "path": "/api/calc"}
]
```

Use [Get Lambda](../get-lambda/) for the code and the other fields.

## Errors

| Status | Code | Cause |
|--------|------|-------|
| 401 | `unauthenticated` | No credentials |
| 403 | `project_required` | An API key or workload without project |
