# Especificación OpenAPI

Devuelve el documento OpenAPI 3.1 generado a partir de las rutas de la API de Glue2. No necesita credenciales.

## Petición

```http
GET /openapi.json
Host: glue2.hola.cloud
```

```bash
curl "https://glue2.hola.cloud/openapi.json"
```

## Respuesta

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

Aquí el documento aparece recortado: `paths` lista las rutas de la [referencia de API](/es/docs/glue2/v1/api-reference/), sin los cuerpos de petición y respuesta.
