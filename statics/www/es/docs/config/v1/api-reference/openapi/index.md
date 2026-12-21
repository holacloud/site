# Especificación OpenAPI

`GET /openapi.json` devuelve la especificación OpenAPI del servicio, generada a partir de sus rutas.

## Autenticación

Ninguna.

## Petición

```bash
curl "https://config.hola.cloud/openapi.json"
```

## Respuesta

`200` con la especificación en JSON.
