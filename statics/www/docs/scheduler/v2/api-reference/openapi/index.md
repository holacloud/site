# OpenAPI document

`GET /openapi.json`

Returns an OpenAPI 3.1 document generated from the routes of the service. It is public: no credential is needed.

## Example

```bash
curl "https://scheduler.hola.cloud/openapi.json"
```

Response `200 OK`: a JSON document with `"openapi": "3.1.0"`, `servers` (the host you called, `https://` and `http://`) and `paths` (every route and method). Request and response bodies are not described there: use this reference for them. The `info` block (`"title": "InceptionGPT"`) is a leftover of the code template and does not describe Scheduler.
