# Leer clave

`GET /v1/collections/{collection}/keys/{key}`

Lee una clave. Todo lo que va después de `/keys/` es la clave, así que puede contener `/`; codifica con porcentajes `?`, `#`, `%` y los espacios. Requiere una credencial del proyecto (consulta [Autenticación](/es/docs/kvnode/v1/api-reference/)).

## Ejemplo

```bash
curl -i "https://kvnode.hola.cloud/v1/collections/sessions/keys/user:1" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Respuesta `200 OK` con `ETag: "4"`:

```json
{"key": "user:1", "value": {"cart": 3}, "version": 4, "updated_at": 1797760800}
```

| Campo | Descripción |
|-------|-------------|
| `key` | La clave |
| `value` | El valor JSON, tal como se escribió |
| `version` | Versión de la clave; también en `ETag` |
| `updated_at` | Hora Unix de la última escritura, en segundos |

Envía `If-None-Match: "4"` para recibir `304 Not Modified` (sin cuerpo) mientras la clave siga en la versión 4.

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `invalid_key` | Vacía, no UTF-8 o de más de 4096 bytes |
| 404 | `not_found` | La clave o la colección no existen |
