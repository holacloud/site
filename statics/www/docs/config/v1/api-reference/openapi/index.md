# OpenAPI specification

`GET /openapi.json` returns the OpenAPI specification of the service, generated from its routes.

## Authentication

None.

## Request

```bash
curl "https://config.hola.cloud/openapi.json"
```

## Response

`200` with the specification as JSON.
