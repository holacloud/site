<h1>Managing Lambda Functions</h1>

After creating a lambda, use the Lambda API to inspect it, update its fields, list the lambdas of the project, or delete it. Every example uses a project API key; a console session with `X-Project` works too (see [Projects, API keys and identity](/docs/platform/identity/)).

## Function Structure

A `javascript` lambda is a script that runs from top to bottom on every request. It does not export a handler: it reads the request and writes the response with global functions.

```javascript
// POST /api/calc  {"a": 1, "op": "+", "b": 2} -> {"result": 3}
function reply(status, data) {
  setHeader("Content-Type", "application/json; charset=utf-8");
  writeStatus(status);
  write(JSON.stringify(data));
}

var input;
try {
  input = JSON.parse(body() || "{}");
} catch (e) {
  input = null;
}

if (!input || typeof input.a !== "number" || typeof input.b !== "number") {
  reply(400, { error: "a and b must be numbers" });
} else if (input.op === "+") {
  reply(200, { result: input.a + input.b });
} else {
  reply(400, { error: "unsupported operation" });
}
```

All the functions (`body`, `param`, `query`, `auth`, `fetch`, `hola.fetch`, `console`...) are in [JavaScript runtime](../runtime/).

The static languages (`static-html`, `static-css` and `static-js`) serve `code` as is on their method and path, with the `Content-Type` `text/html`, `text/css` or `text/javascript`.

## Updating a Lambda

`PATCH /api/v0/lambdas/{lambda_id}` changes only the fields you send: `name`, `language`, `code`, `method`, `path`.

```bash
curl -X PATCH "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"method": "POST", "path": "/api/hello", "code": "write(\"Hello, \" + body());"}'
```

The response is the updated lambda. The change is served at once: the old method and path stop answering. If the new `code` does not compile, the lambda is not changed and the response is `400` with the error, for example:

```json
{"error": {"code": "lambda_compile_error", "message": "the code does not compile: SyntaxError: (anonymous): Line 1:25 Unexpected token ;", "hint": "...", "docs_url": "..."}}
```

## Viewing Lambda Details

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Listing All Lambdas

Lists the lambdas of the project (without their code):

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Deleting a Lambda

```bash
curl -X DELETE "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

The response is the deleted lambda, and its route stops answering at once.

## Permissions

Any identity of the project can read and run its lambdas; creating, updating and deleting them needs the owner role. A lambda of another project answers `403 forbidden`. See the [API reference](../api-reference/) for every endpoint and error.
