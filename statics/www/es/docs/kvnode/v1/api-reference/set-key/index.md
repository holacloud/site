# Escribir clave

`POST /v1/collections/{collection}/keys/{key}`

Crea o sustituye el valor de una clave. La colección se crea si no existe. Requiere el rol owner (consulta [Autenticación](/es/docs/kvnode/v1/api-reference/)).

## Cuerpo

Exactamente un objeto JSON con un campo:

| Campo | Tipo | Descripción |
|-------|------|-------------|
| `value` | cualquier JSON | Obligatorio. Hasta 1 MiB |

## Cabeceras

| Cabecera | Descripción |
|----------|-------------|
| `If-Match: "<version>"` | Opcional. Escribe solo si la clave está en esa versión |
| `If-None-Match: *` | Opcional. Escribe solo si la clave no existe |
| `Idempotency-Key` | Opcional. Hace que los reintentos sean seguros (consulta [Colecciones y claves](/es/docs/kvnode/v1/colecciones-y-claves/)) |

## Ejemplo

```bash
curl -X POST "https://kvnode.hola.cloud/v1/collections/sessions/keys/user:1" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"value": {"cart": 3}}'
```

Respuesta `200 OK`, con la nueva versión también en la cabecera `ETag`:

```json
{"ok": true, "seq": 8, "version": 4}
```

`version` es la nueva versión de la clave; `seq` es la posición de la escritura en el log de la colección.

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `invalid_json` | Falta `value`, hay campos de más o el JSON no es válido |
| 400 | `invalid_key` | Vacía, no UTF-8 o de más de 4096 bytes |
| 400 | `invalid_precondition` | Cabeceras de condición mal formadas |
| 409 | `idempotency_conflict` | `Idempotency-Key` reutilizada con una petición distinta |
| 412 | `version_conflict` | La condición no se cumplió |
| 413 | `value_too_large` | El valor ocupa más de 1 MiB |
| 507 | `dataset_capacity_exceeded` | El nodo está lleno |
