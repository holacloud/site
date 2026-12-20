# Documento OpenAPI

`GET /openapi.json`

Devuelve un documento OpenAPI 3.1 generado a partir de las rutas del servicio. Es público: no hace falta ninguna credencial.

## Ejemplo

```bash
curl "https://scheduler.hola.cloud/openapi.json"
```

Respuesta `200 OK`: un documento JSON con `"openapi": "3.1.0"`, `servers` (el host al que llamaste, con `https://` y `http://`) y `paths` (cada ruta y método). Los cuerpos de las peticiones y respuestas no se describen ahí: consulta esta referencia. El bloque `info` (`"title": "InceptionGPT"`) es un resto de la plantilla del código y no describe Scheduler.
