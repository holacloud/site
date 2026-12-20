# Reprogramar tarea

`POST /schedulers/{scheduler-id}/tasks/{task-id}/reschedule`

Mueve una tarea programada a otra hora, conservando su payload y sus etiquetas. Requiere el rol owner (consulta [Autenticación](/es/docs/scheduler/v1/api-reference/)).

## Cuerpo

| Campo | Tipo | Descripción |
|-------|------|-------------|
| `future` | string | Hora RFC 3339 |
| `delay` | string | Duración de Go desde ahora, como `15m` |

Envía exactamente uno de los dos.

## Ejemplo

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/email-43/reschedule" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"delay": "15m"}'
```

Respuesta: `204 No Content`.

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `invalid_json` | El cuerpo no es JSON válido |
| 400 | `validation_error` | Se envían los dos o ninguno de `future` y `delay`, o un valor no válido |
| 404 | `not_found` | El scheduler no existe |
| 404 | `task_not_found` | La tarea no existe |
| 409 | `task_in_flight` | La tarea está reservada; confírmala o espera a que caduque su lease |
