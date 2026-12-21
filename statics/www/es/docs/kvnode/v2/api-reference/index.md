# Referencia de la API de KVNode

URL base: `https://kvnode.hola.cloud`

| Método | Ruta | Descripción |
|--------|------|-------------|
| GET | [/v1/collections](/es/docs/kvnode/v1/api-reference/list-collections/) | Lista las colecciones del proyecto |
| POST | [/v1/collections/{collection}](/es/docs/kvnode/v1/api-reference/create-collection/) | Crea una colección |
| DELETE | [/v1/collections/{collection}](/es/docs/kvnode/v1/api-reference/delete-collection/) | Borra una colección y sus claves |
| GET | [/v1/collections/{collection}/keys](/es/docs/kvnode/v1/api-reference/list-keys/) | Lista claves y valores |
| GET | [/v1/collections/{collection}/keys/{key}](/es/docs/kvnode/v1/api-reference/get-key/) | Lee una clave |
| POST | [/v1/collections/{collection}/keys/{key}](/es/docs/kvnode/v1/api-reference/set-key/) | Escribe una clave |
| DELETE | [/v1/collections/{collection}/keys/{key}](/es/docs/kvnode/v1/api-reference/delete-key/) | Borra una clave |
| GET | [/healthz, /livez, /startupz, /readyz](/es/docs/kvnode/v1/api-reference/health-check/) | Sondas de salud (públicas) |

Las rutas `GET` también responden a `HEAD`. Los demás métodos reciben `405 method_not_allowed` con una cabecera `Allow`, y las rutas desconocidas `404 not_found`.

## Autenticación

Los endpoints de datos (`/v1/collections...`) necesitan una credencial de un proyecto, enviada a través de Glue: una API key del proyecto (cabeceras `Api-Key` y `Api-Secret`), una sesión de la consola con `X-Project` o una credencial de workload. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

```bash
curl "https://kvnode.hola.cloud/v1/collections" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

- Las colecciones pertenecen al proyecto de la credencial; las colecciones de otros proyectos son invisibles (`404`).
- Las lecturas (`GET`, `HEAD`) necesitan cualquier identidad del proyecto. Las escrituras y los borrados necesitan el rol owner, que hoy tienen todos los miembros y todas las API keys del proyecto.
- Las sondas de salud son públicas.

## Endpoints de operador

`GET /v1/status`, `GET /v1/metrics`, `GET /metrics` (Prometheus) y `POST /v1/replicate` (el stream de replicación entre nodos) son para quienes operan el servicio. Necesitan los tokens de operador propios de KVNode; las credenciales de proyecto reciben `403 forbidden`.

## Errores

Los errores de autenticación, de rutas y de proyecto usan el formato de la plataforma:

```json
{"error": {"code": "project_required", "message": "...", "hint": "...", "docs_url": "..."}}
```

| Estado | Código | Significado |
|--------|--------|-------------|
| 401 | `unauthenticated` | Sin credencial, o con una credencial no válida |
| 403 | `project_required` | La credencial no tiene proyecto (una sesión sin `X-Project`) |
| 403 | `forbidden` | No eres owner del proyecto, o es un endpoint de operador |
| 400 | `invalid_collection` | El nombre de la colección es demasiado largo para el proyecto |
| 404 | `not_found` | No hay ningún endpoint en esta ruta |
| 405 | `method_not_allowed` | Método no admitido en esta ruta |

Los errores de datos son `{"ok": false, "error": "<code>", "message": "..."}`:

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `invalid_json` | El cuerpo no es `{"value": <JSON>}` |
| 400 | `invalid_collection`, `invalid_key` | Nombre de colección o clave no válidos |
| 400 | `invalid_precondition` | `If-Match`, `If-None-Match` o `Idempotency-Key` mal formados |
| 404 | `not_found` | La clave no existe |
| 404 | `missing_collection` | La colección no existe |
| 409 | `idempotency_conflict` | `Idempotency-Key` reutilizada con una petición distinta |
| 409 | `collection_busy` | La colección tiene escrituras pendientes; reintenta el borrado |
| 412 | `version_conflict` | La condición `If-Match` o `If-None-Match: *` no se cumplió |
| 413 | `value_too_large`, `body_too_large` | Valor de más de 1 MiB, o cuerpo de más de 2 MiB |
| 507 | `dataset_capacity_exceeded` | El nodo está lleno |
| 502 | `parent_unavailable` | El nodo no pudo reenviar la escritura |
| 500 | `internal_error` | Error inesperado |
