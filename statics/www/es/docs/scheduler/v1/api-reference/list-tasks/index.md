# Listar tareas

`GET /schedulers/{scheduler-id}/tasks`

Devuelve las tareas programadas y las tareas en curso de un scheduler, como dos listas paginadas por separado. Requiere una credencial del proyecto (consulta [Autenticación](/es/docs/scheduler/v1/api-reference/)).

## Parámetros de consulta

| Parámetro | Por defecto | Descripción |
|-----------|-------------|-------------|
| `scheduled_page` | 1 | Página de la lista `scheduled` |
| `scheduled_per_page` | 25 | Tamaño de página de `scheduled` (100 como máximo) |
| `inflight_page` | 1 | Página de la lista `inflight` |
| `inflight_per_page` | 25 | Tamaño de página de `inflight` (100 como máximo) |
| `label` | | Deja las tareas que tienen esta etiqueta (sin distinguir mayúsculas) |
| `search` | | Deja las tareas cuyo id, etiquetas o payload contienen el texto (sin distinguir mayúsculas, hasta 256 caracteres) |

## Ejemplo

```bash
curl "https://scheduler.hola.cloud/schedulers/jobs/tasks?label=email" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Respuesta `200 OK`:

```json
{
  "scheduled": [
    {"id": "email-43", "future": "2026-12-20T10:20:00Z", "payload": {"to": "other@example.com"}, "labels": ["email"]}
  ],
  "inflight": [
    {"id": "email-42", "future": "2026-12-20T10:10:00Z", "lease_expires_at": "2026-12-20T10:11:30Z", "payload": {"to": "user@example.com"}, "labels": ["email"]}
  ],
  "scheduled_meta": {"page": 1, "per_page": 25, "total": 1, "total_pages": 1},
  "inflight_meta": {"page": 1, "per_page": 25, "total": 1, "total_pages": 1},
  "applied_filters": {"label": "email"}
}
```

`future` es la hora a la que la tarea quedó (o quedará) disponible; `lease_expires_at` solo aparece en las tareas en curso. `applied_filters` solo aparece cuando se usa `label` o `search`.

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `validation_error` | Un parámetro de página no es un entero positivo, o un filtro es demasiado largo |
| 404 | `not_found` | El scheduler no existe |
