<h1>Invoking Lambda Functions</h1>

Lambdas are invoked on the hosts of their project, by method and path. The Lambda API also has endpoints to test a lambda by its id.

## On Your Project's Hosts

A [`lambda` router](/docs/platform/routing/) sends the requests of a host (or of some path prefixes of it) to the project's lambdas. Glue does not rewrite the path, so the lambda path must include the router prefix: with a router on `/api`, a lambda with the path `/api/items/{id}` answers `https://app.example.com/api/items/42`.

```bash
curl -X POST "https://app.example.com/api/calc" \
  -H "Content-Type: application/json" \
  -d '{"a": 1, "op": "+", "b": 2}'
```

These routes are **public**: no credentials are needed. When the caller has a session or credentials, `auth()` returns its verified identity (otherwise `null`), so the lambda decides what to allow. See [JavaScript runtime](../runtime/).

### How Routes Match

| Lambda path | Matches | Does not match |
|---|---|---|
| `/api/hello` | `/api/hello` | `/api/hello/`, `/api/Hello`, `/api` |
| `/api/items/{id}` | `/api/items/42` (`param("id")` is `"42"`) | `/api/items`, `/api/items/42/x` |
| `/files/*` | `/files/a/b.txt` (`param("*")` is `"a/b.txt"`) | `/files` |

- Paths are matched segment by segment and are case-sensitive. A trailing `/` is a different path.
- `{name}` matches exactly one segment; `*` at the end matches the rest of the path.
- `method` must be the exact uppercase method (`GET`, `POST`...), or `*` for any method.
- The query string is not part of the path: read it with `query(name)`.
- If two lambdas of the project have the same method and path, the newest one answers.
- A lambda without `method` or `path` is not served.
- When no lambda serves the path, the answer is `404` `lambda_not_found`; when the path exists with other methods, `405` `method_not_allowed` with an `Allow` header. A `HEAD` request is served by the `GET` lambda.
- A lambda that fails before writing a response answers `500` `lambda_error`, or `504` `lambda_timeout`; one whose code does not compile, `500` `lambda_compile_error`.

These errors are JSON, with the `request_id` to find the details in the project logs:

```json
{"error": {"code": "lambda_not_found", "message": "no lambda of this project serves GET /api/helo", "hint": "...", "docs_url": "...", "request_id": "req-..."}}
```

### Webhooks

Point the third-party service at a route of your host, for example `https://app.example.com/webhooks/github` for a lambda with method `POST` and path `/webhooks/github`. Verify the request inside the lambda (for example, a shared secret in a header), because the route is public.

## Testing a Lambda by Id

The Lambda API runs a lambda by its id. These endpoints need credentials of the lambda's project (an API key, or a session with `X-Project`), and accept any method; the query string, headers and body are passed to the lambda. Path parameters are empty here: `param()` returns `""`.

`/api/v0/run/{lambda_id}` returns the output and the console logs as JSON:

```bash
curl -X POST "https://lambda.hola.cloud/api/v0/run/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"a": 1, "op": "+", "b": 2}'
```

```json
{"body": "{\"result\":3}", "elapsed": "2.1ms", "logs": [{"level": "LOG", "text": "calc 1 + 2 = 3", "timestamp": 1766223000123}]}
```

`/run/{lambda_id}` returns the lambda's response as is (status, headers and body):

```bash
curl -X POST "https://lambda.hola.cloud/run/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"a": 1, "op": "+", "b": 2}'
```

## Mux Preview

`/mux/{project_id}/{path}` on `lambda.hola.cloud` serves the project's routes on the Lambda API host, like the project's hosts do. The console editor uses it to preview lambdas. It needs a user session and only serves the lambdas the calling user created (any other route gets `403 forbidden`): to call the lambdas of a project, use its hosts.

## Running Invocations

`GET /ongoing` lists the invocations of the project's lambdas that are running right now (see [List Ongoing Invocations](../api-reference/ongoing/)).

## Limits

An invocation runs for at most 10 seconds and gets a new JavaScript VM. `fetch` waits at most 10 seconds and reads about 1 MiB. See [JavaScript runtime](../runtime/) for the details.
