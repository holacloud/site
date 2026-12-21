# OpenAPI Specification

Returns the OpenAPI 3.1 document generated from the routes of Run. It needs no credentials.

## Request

```http
GET /openapi.json
Host: run.hola.cloud
```

```bash
curl "https://run.hola.cloud/openapi.json"
```

## Response

```json
{
  "openapi": "3.1.0",
  "info": {
    "title": "HolaRun",
    "version": "1"
  },
  "servers": [
    {"url": "https://run.hola.cloud"},
    {"url": "http://run.hola.cloud"}
  ],
  "paths": {
    "/api/service/images": {
      "get": {"operationId": "ServiceImages", "responses": {}}
    }
  }
}
```

The document is shortened here. It lists the paths and methods, but not the request and response bodies: this reference describes them.
