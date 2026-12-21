# Run Lambda with Logs

`/api/v0/run/{lambda_id}` runs a lambda by its id and returns its output and its console logs as JSON. It is meant for testing (the console editor uses it). It accepts any HTTP method; the query string, headers and body are passed to the lambda. `param()` returns `""`: there is no route path here.

Any identity of the lambda's project can run it. See [Authentication](../).

## Path Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `lambda_id` | string | Lambda identifier |

## Example

```bash
curl -X POST "https://lambda.hola.cloud/api/v0/run/0d9e8f7a-6b5c-4d3e-2f1a-0b9c8d7e6f5a" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"a": 1, "op": "+", "b": 2}'
```

## Response

```json
{
  "body": "{\"result\":3}",
  "elapsed": "2.1ms",
  "logs": [
    {"level": "LOG", "text": "calc 1 + 2 = 3", "timestamp": 1766223000123}
  ]
}
```

| Field | Description |
|-------|-------------|
| `body` | What the lambda wrote, as a string |
| `logs` | Its `console` lines (`level` is `LOG`, `INFO`, `WARN`, `ERROR` or `DEBUG`; `timestamp` in milliseconds), and the uncaught exception if any, as an `ERROR` line. `null` when there are none |
| `elapsed` | Execution time |

The status code and headers set by the lambda (`writeStatus`, `setHeader`) are applied to this response too. For the static languages the response is `{"body": "", "logs": [], "elapsed": "..."}`.

## Errors

| Status | Body | Cause |
|--------|------|-------|
| 400 | `{"error": "ERROR: lambda <id>: <message>"}` | The code does not compile |
| 401 | `{"error": {"code": "unauthenticated", ...}}` | No credentials |
| 403 | `{"error": {"code": "forbidden", ...}}` | The lambda belongs to another project |
| 404 | `{"error": "Lambda '<id>' not found"}` | No lambda with that id |
