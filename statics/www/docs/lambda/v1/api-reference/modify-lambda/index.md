# Modify Lambda

`PATCH /api/v0/lambdas/{lambda_id}` changes the fields you send and leaves the others as they are. The new route and code are served at once; an old method or path stops answering.

Needs the owner role on the lambda's project. See [Authentication](../).

## Path Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `lambda_id` | string | Lambda identifier |

## Request Body

All fields are optional.

| Field | Type | Description |
|-------|------|-------------|
| `name` | string | Lambda name |
| `language` | string | `javascript` (any other value), `static-html`, `static-css`, or `static-js` |
| `code` | string | JavaScript source or static content. JavaScript must compile |
| `method` | string | HTTP method of its route, or `*` for any method |
| `path` | string | HTTP path of its route |

## Example

```bash
curl -X PATCH "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"code": "write(\"Hello again\");"}'
```

## Response

`200` with the whole updated lambda (the same object as [Get Lambda](../get-lambda/)).

## Errors

| Status | Body | Cause |
|--------|------|-------|
| 400 | `{"error": {"code": "lambda_compile_error", "message": "the code does not compile: SyntaxError: ...", ...}}` | `code` does not compile; nothing is changed |
| 401 | `{"error": {"code": "unauthenticated", ...}}` | No credentials |
| 403 | `{"error": {"code": "forbidden", ...}}` | The lambda belongs to another project, or the owner role is missing |
| 404 | `{"error": "Lambda '<id>' not found"}` | No lambda with that id |
| 502 | `{"error": "Could not persist the lambda"}` | The lambda could not be read or saved |
