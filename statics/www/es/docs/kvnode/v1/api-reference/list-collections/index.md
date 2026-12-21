# Listar colecciones

`GET /v1/collections`

Devuelve los nombres de las colecciones del proyecto, en orden alfabético. Requiere una credencial del proyecto (consulta [Autenticación](/es/docs/kvnode/v1/api-reference/)).

## Ejemplo

```bash
curl "https://kvnode.hola.cloud/v1/collections" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Respuesta `200 OK`:

```json
{"collections": ["sessions", "settings"]}
```

Solo se listan las colecciones del proyecto, con sus nombres cortos.
