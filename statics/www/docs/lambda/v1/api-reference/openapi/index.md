# OpenAPI Specification

`GET /openapi` returns an OpenAPI 3.0 document generated from the routes of the Lambda API. It does not need credentials.

## Example

```bash
curl "https://lambda.hola.cloud/openapi"
```

## Response

Abridged:

```json
{
    "openapi": "3.0.0",
    "info": {"version": "1", "title": "Gopress"},
    "servers": [{"url": "https://fincaman.dataless.io"}],
    "paths": {
        "/api/v0/lambdas": {"get": {"operationId": "ListLambdas"}, "post": {"operationId": "CreateLambda"}},
        "/api/v0/lambdas/{lambda_id}": {"get": {"operationId": "GetLambda"}}
    },
    "components": {"schemas": {}}
}
```

The document is generated automatically and is incomplete: its `info` and `servers` are placeholders (use `https://lambda.hola.cloud`), and responses and errors are not described. This reference is the authoritative description of the API.
