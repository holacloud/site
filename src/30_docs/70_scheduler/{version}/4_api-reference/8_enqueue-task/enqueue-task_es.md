# Encolar tarea

`POST /schedulers/{scheduler-id}/tasks`

Añade una tarea que queda disponible a una hora dada. Requiere el rol owner (consulta [Autenticación](/es/docs/scheduler/v1/api-reference/)).

## Cuerpo

| Campo | Tipo | Descripción |
|-------|------|-------------|
| `id` | string | Obligatorio. Único en el scheduler mientras la tarea exista |
| `future` | string | Hora RFC 3339 a la que la tarea queda disponible |
| `delay` | string | Duración de Go desde ahora, como `30s`, `5m` o `1h30m` |
| `payload` | cualquier JSON | Opcional. Se devuelve tal cual cuando se reserva la tarea |
| `labels` | string[] | Opcional. Hasta 16 etiquetas de hasta 64 caracteres; los duplicados se eliminan |

Envía exactamente uno de `future` y `delay`.

## Ejemplo

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"id": "email-42", "delay": "10m", "payload": {"to": "user@example.com"}, "labels": ["email"]}'
```

Respuesta: `202 Accepted` con el cuerpo vacío.

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `invalid_json` | El cuerpo no es JSON válido |
| 400 | `validation_error` | Falta el `id`, se envían los dos o ninguno de `future` y `delay`, hora o duración no válida, demasiadas etiquetas o demasiado largas |
| 404 | `not_found` | El scheduler no existe |
| 409 | `task_already_exists` | Ya hay una tarea con ese id programada o en curso |
