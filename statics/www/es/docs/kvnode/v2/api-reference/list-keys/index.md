# Listar claves

`GET /v1/collections/{collection}/keys`

Devuelve las claves y sus valores en orden lexicográfico, una página cada vez. Requiere una credencial del proyecto (consulta [Autenticación](/es/docs/kvnode/v1/api-reference/)).

## Parámetros de consulta

| Parámetro | Descripción |
|-----------|-------------|
| `prefix` | Opcional. Solo las claves que empiezan por él |
| `start` | Opcional. Primera clave que se devuelve (incluida); usa el `next` de la página anterior |
| `limit` | Opcional. De 1 a 1000; cualquier otro valor usa el valor por defecto, 100 |

## Ejemplo

```bash
curl "https://kvnode.hola.cloud/v1/collections/sessions/keys?prefix=user:&limit=2" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Respuesta `200 OK`:

```json
{
  "items": [
    {"key": "user:1", "value": {"cart": 3}, "version": 4, "updated_at": 1797760800},
    {"key": "user:2", "value": {"cart": 0}, "version": 1, "updated_at": 1797760805}
  ],
  "next": "user:3"
}
```

`next` solo aparece cuando hay más claves.

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 404 | `missing_collection` | La colección no existe |
