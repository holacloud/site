# Salud del scheduler

`GET /schedulers/{scheduler-id}/health`

Devuelve el número de tareas programadas y en curso de un scheduler. Requiere una credencial del proyecto (consulta [Autenticación](/es/docs/scheduler/v1/api-reference/)).

## Ejemplo

```bash
curl "https://scheduler.hola.cloud/schedulers/jobs/health" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Respuesta `200 OK`:

```json
{"status": "ok", "ready": true, "scheduled": 4, "inflight": 1, "scheduler_id": "jobs"}
```

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `validation_error` | Id de scheduler no válido |
| 404 | `not_found` | El scheduler no existe |
