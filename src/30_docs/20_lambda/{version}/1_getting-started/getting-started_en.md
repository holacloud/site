<h1>Getting Started with Lambda</h1>

This guide creates a JavaScript lambda with the Lambda API, tests it, and publishes it on a host of your project.

## Prerequisites

- A HolaCloud project and a project API key (**project > API keys** in the console), exported as `HOLA_API_KEY` and `HOLA_API_SECRET`. See [Projects, API keys and identity](/docs/platform/identity/).
- [curl](https://curl.se/) installed on your machine.

## Step 1: Create a Lambda

A JavaScript lambda is a script: it reads the request with functions such as `query()` and writes the response with `write()` (see [JavaScript runtime](../runtime/)).

```bash
curl -X POST "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "hello",
    "language": "javascript",
    "method": "GET",
    "path": "/api/hello",
    "code": "setHeader(\"Content-Type\", \"application/json\");\nwrite(JSON.stringify({ message: \"Hello, \" + (query(\"name\") || \"world\") }));"
  }'
```

Response:

```json
{
  "id": "6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b",
  "created_timestamp": 1766223000123456789,
  "owner": "user-123",
  "project_id": "project-123",
  "name": "hello",
  "language": "javascript",
  "code": "setHeader(\"Content-Type\", \"application/json\");\nwrite(JSON.stringify({ message: \"Hello, \" + (query(\"name\") || \"world\") }));",
  "method": "GET",
  "path": "/api/hello"
}
```

Save the `id`: it is the `lambda_id` of the other endpoints.

## Step 2: List Lambdas

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
[
  {"id": "6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b", "name": "hello", "method": "GET", "path": "/api/hello"}
]
```

## Step 3: Test It

`/api/v0/run/{lambda_id}` runs the lambda and returns its output together with its console logs:

```bash
curl "https://lambda.hola.cloud/api/v0/run/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b?name=Ana" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"body": "{\"message\":\"Hello, Ana\"}", "elapsed": "1.2ms", "logs": null}
```

## Step 4: Publish It on Your Host

The project's hosts serve its lambdas through a `lambda` router. Add one for `/api` to the project's routers, in the console or with the Projects API (see [Routing and static sites](/docs/platform/routing/)):

```json
{"type": "lambda", "hosts": [{"name": "app.example.com"}], "paths": ["/api"], "config": {}}
```

Now anyone can call the lambda on its method and path:

```bash
curl "https://app.example.com/api/hello?name=Ana"
```

```json
{"message":"Hello, Ana"}
```

The [hola CLI](/docs/cli/) does all of this from a `hola.yaml` file: it creates the lambdas from local `.js` files and sets the routes.

## Next Steps

- [JavaScript runtime](../runtime/): every function available to a lambda, and its limits.
- [Managing Lambda Functions](../managing-functions/): update code and routes, delete lambdas.
- [Invoking Lambda Functions](../invoking-functions/): how routes match requests, and the test endpoints.
