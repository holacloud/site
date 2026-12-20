# Crear colección

`POST /v1/collections/{collection}`

Crea una colección en el proyecto. Es idempotente: una colección que ya existe no es un error. Escribir una clave también crea su colección, así que esta llamada es opcional. Requiere el rol owner (consulta [Autenticación](/es/docs/kvnode/v1/api-reference/)).

El nombre empieza por una letra o un dígito y contiene letras, dígitos, `_`, `-` o `.`; junto con el id del proyecto debe caber en 128 caracteres (consulta [Colecciones y claves](/es/docs/kvnode/v1/colecciones-y-claves/)).

## Ejemplo

```bash
curl -X POST "https://kvnode.hola.cloud/v1/collections/sessions" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Respuesta `200 OK`:

```json
{"ok": true, "collection": "sessions"}
```

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `invalid_collection` | Nombre no válido o demasiado largo |
| 507 | `dataset_capacity_exceeded` | El nodo no admite más colecciones |
