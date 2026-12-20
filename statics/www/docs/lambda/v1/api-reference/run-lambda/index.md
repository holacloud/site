# Run Lambda

`/run/{lambda_id}` runs a lambda by its id and returns its response as is: the status, headers and body written by the lambda. It accepts any HTTP method; the query string, headers and body are passed to the lambda. `param()` returns `""`: there is no route path here.

It is **not public**: any identity of the lambda's project can run it (see [Authentication](../)). To expose a lambda to anyone, serve it on a host of the project (see [Invoking Lambda Functions](../../invoking-functions/)).

## Path Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `lambda_id` | string | Lambda identifier |

## Example

```bash
curl "https://lambda.hola.cloud/run/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b?name=Ana" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Response

The lambda's own response, for example:

```text
Hello, Ana
```

The static languages answer an empty body here; they are served on the project's hosts.

## Errors

| Status | Body | Cause |
|--------|------|-------|
| 400 | `{"error": "ERROR: lambda <id>: <message>"}` | The code does not compile |
| 401 | `{"error": {"code": "unauthenticated", ...}}` | No credentials |
| 403 | `{"error": {"code": "forbidden", ...}}` | The lambda belongs to another project |
| 404 | `{"error": "Lambda '<id>' not found"}` | No lambda with that id |
