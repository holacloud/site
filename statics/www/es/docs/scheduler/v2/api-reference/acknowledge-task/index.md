# Confirmar tarea

`DELETE /schedulers/{scheduler-id}/tasks/{task-id}`

Elimina una tarea. Los workers la llaman cuando terminan una tarea reservada; también cancela una tarea que todavía está programada. Requiere el rol owner (consulta [Autenticación](/es/docs/scheduler/v1/api-reference/)).

## Ejemplo

```bash
curl -X DELETE "https://scheduler.hola.cloud/schedulers/jobs/tasks/email-42" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Respuesta: `204 No Content`.

Si el lease ya caducó, la tarea ha vuelto a la lista de programadas y esta llamada la elimina igualmente, aunque otro worker la haya reservado de nuevo mientras tanto.

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 404 | `not_found` | El scheduler no existe |
| 404 | `task_not_found` | La tarea no existe (ya confirmada o nunca encolada) |
