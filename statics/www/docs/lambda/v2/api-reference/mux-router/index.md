# Mux Preview

`/mux/{project_id}/*` serves the routes of a project on the Lambda API host, matching method and path like the project's hosts do: `/mux/project-123/api/hello` is served by the lambda with the path `/api/hello`. The console editor uses it to preview lambdas.

It is restricted on purpose, because it runs on the Lambda API origin, where the visitor's session is valid:

- It needs a **user session** (a console cookie). With an API key or a workload, every matched route answers `403`.
- It only serves the lambdas **created by the calling user**. A route of a lambda created by someone else answers `403 forbidden`, with the hint to use the project domain.

To call the lambdas of a project, use its hosts (see [Invoking Lambda Functions](../../invoking-functions/)).

## Path Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `project_id` | string | The project id (for lambdas created before projects, the owner's user id) |
| `*` | path | The route path |

## Example

```bash
curl "https://lambda.hola.cloud/mux/project-123/api/hello?name=Ana" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## Response

The lambda's own response. When no lambda serves the path, `404` `lambda_not_found`; when it exists with other methods, `405` `method_not_allowed`. See [Invoking functions](/docs/lambda/v1/invoking-functions/).

## Errors

| Status | Code | Cause |
|--------|------|-------|
| 401 | `unauthenticated` | No credentials |
| 403 | `forbidden` | The matched lambda was not created by the calling user |
