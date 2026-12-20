# Especificación OpenAPI

`GET /openapi` devuelve un documento OpenAPI 3.0 generado a partir de las rutas de la API de Lambda. No requiere credenciales.

## Ejemplo

```bash
curl "https://lambda.hola.cloud/openapi"
```

## Respuesta

Resumida:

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

El documento se genera automáticamente y está incompleto: sus `info` y `servers` son valores provisionales (usa `https://lambda.hola.cloud`), y no describe las respuestas ni los errores. Esta documentación es la descripción fiable de la API.
