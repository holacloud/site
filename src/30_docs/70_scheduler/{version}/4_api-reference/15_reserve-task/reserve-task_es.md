# Reservar tarea

`POST /schedulers/{scheduler-id}/tasks/reserve`

Toma la tarea disponible más antigua y se la cede a quien llama con un lease de `worktime`. Si no hay ninguna tarea disponible, la petición espera hasta `worktime` a que aparezca una. Requiere el rol owner (consulta [Autenticación](/es/docs/scheduler/v1/api-reference/)).

## Cuerpo

| Campo | Tipo | Descripción |
|-------|------|-------------|
| `worktime` | string | Obligatorio. Duración de Go positiva, como `30s` o `2m`: el lease y también la espera máxima |

## Ejemplo

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/reserve" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"worktime": "30s"}'
```

Respuesta `200 OK`:

```json
{
  "id": "email-42",
  "payload": {"to": "user@example.com"},
  "lease_expires_at": "2026-12-20T10:10:30Z",
  "labels": ["email"]
}
```

Si no queda ninguna tarea disponible dentro de `worktime`, la respuesta es `204 No Content` con el cuerpo vacío.

Confirma la tarea con [`DELETE`](/es/docs/scheduler/v1/api-reference/acknowledge-task/) antes de `lease_expires_at`, o [extiende el lease](/es/docs/scheduler/v1/api-reference/extend-lease/). Si no, vuelve a la cola.

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `invalid_json` | El cuerpo no es JSON válido |
| 400 | `validation_error` | Falta `worktime`, no es válido o no es positivo |
| 404 | `not_found` | El scheduler no existe |
