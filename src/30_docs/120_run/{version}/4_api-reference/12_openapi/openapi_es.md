# Especificación OpenAPI

Devuelve el documento OpenAPI 3.1 generado a partir de las rutas de Run. No necesita credenciales.

## Petición

```http
GET /openapi.json
Host: run.hola.cloud
```

```bash
curl "https://run.hola.cloud/openapi.json"
```

## Respuesta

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

Aquí el documento aparece recortado. Lista las rutas y los métodos, pero no los cuerpos de petición y respuesta: esta referencia los describe.
