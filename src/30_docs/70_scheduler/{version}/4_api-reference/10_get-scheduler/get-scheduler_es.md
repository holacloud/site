# Obtener scheduler

`GET /schedulers/{scheduler-id}`

Devuelve un scheduler del proyecto con su número actual de tareas. Requiere una credencial del proyecto (consulta [Autenticación](/es/docs/scheduler/v1/api-reference/)).

## Ejemplo

```bash
curl "https://scheduler.hola.cloud/schedulers/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Respuesta `200 OK`:

```json
{
  "scheduler": {
    "id": "jobs",
    "project_id": "project-123",
    "ready": true,
    "scheduled": 4,
    "inflight": 1,
    "display_name": "Background jobs",
    "created_at": "2026-12-20T10:00:00Z",
    "updated_at": "2026-12-20T10:00:00Z"
  }
}
```

`GET /schedulers/default` siempre funciona: el scheduler por defecto se crea en el primer uso.

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `validation_error` | Id de scheduler no válido |
| 404 | `not_found` | El proyecto no tiene ningún scheduler con ese id |
