# Extender lease

`POST /schedulers/{scheduler-id}/tasks/{task-id}/extend`

Da más tiempo a un worker sobre una tarea que ha reservado. La extensión se suma a la caducidad actual del lease. Requiere el rol owner (consulta [Autenticación](/es/docs/scheduler/v1/api-reference/)).

## Cuerpo

| Campo | Tipo | Descripción |
|-------|------|-------------|
| `extension` | string | Obligatorio. Duración de Go positiva, como `30s` o `5m` |

## Ejemplo

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/email-42/extend" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"extension": "1m"}'
```

Respuesta `200 OK`:

```json
{"lease_expires_at": "2026-12-20T10:12:30Z"}
```

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `invalid_json` | El cuerpo no es JSON válido |
| 400 | `validation_error` | Falta `extension` o no es válida |
| 400 | `invalid_lease` | `extension` es cero o negativa |
| 404 | `not_found` | El scheduler no existe |
| 404 | `task_not_found` | La tarea no está en curso (no reservada, o con el lease ya caducado) |
