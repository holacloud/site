# OpenAPI Spec

Returns the OpenAPI 3.1 document generated from the routes of the Glue2 API. It needs no credentials.

## Request

```http
GET /openapi.json
Host: glue2.hola.cloud
```

```bash
curl "https://glue2.hola.cloud/openapi.json"
```

## Response

```json
{
  "openapi": "3.1.0",
  "info": {
    "title": "HolaCloud - Glue2",
    "description": "The software that keeps all HolaCloud services together.",
    "version": "v2.3.1"
  },
  "servers": [
    {"url": "https://glue2.hola.cloud"},
    {"url": "http://glue2.hola.cloud"}
  ],
  "paths": {}
}
```

The document is shortened here: `paths` lists the routes of the [API reference](/docs/glue2/v1/api-reference/), without the request and response bodies.
