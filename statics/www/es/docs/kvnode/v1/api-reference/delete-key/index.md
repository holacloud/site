# Borrar clave

`DELETE /v1/collections/{collection}/keys/{key}`

Borra una clave. La clave conserva su historial de versiones: el borrado recibe una nueva versión y una escritura posterior continúa a partir de ella. Requiere el rol owner (consulta [Autenticación](/es/docs/kvnode/v1/api-reference/)).

## Cabeceras

| Cabecera | Descripción |
|----------|-------------|
| `If-Match: "<version>"` | Opcional. Borra solo si la clave está en esa versión |
| `Idempotency-Key` | Opcional. Hace que los reintentos sean seguros (consulta [Colecciones y claves](/es/docs/kvnode/v1/colecciones-y-claves/)) |

## Ejemplo

```bash
curl -X DELETE "https://kvnode.hola.cloud/v1/collections/sessions/keys/user:1" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Respuesta `200 OK`, con la nueva versión también en la cabecera `ETag`:

```json
{"ok": true, "seq": 9, "version": 5}
```

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `invalid_precondition` | `If-Match` o `Idempotency-Key` mal formados |
| 409 | `idempotency_conflict` | `Idempotency-Key` reutilizada con una petición distinta |
| 412 | `version_conflict` | La clave no está en la versión de `If-Match` |
