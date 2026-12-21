# Stream de tareas

`GET /schedulers/{scheduler-id}/tasks/stream`

Un stream de [Server-Sent Events](https://developer.mozilla.org/docs/Web/API/Server-sent_events) con las tareas de un scheduler. Requiere una credencial del proyecto (consulta [Autenticación](/es/docs/scheduler/v1/api-reference/)).

Acepta los mismos parámetros de consulta que [Listar tareas](/es/docs/scheduler/v1/api-reference/list-tasks/) (páginas, `label`, `search`).

## Ejemplo

```bash
curl -N "https://scheduler.hola.cloud/schedulers/jobs/tasks/stream" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

La respuesta tiene `Content-Type: text/event-stream`. El primer evento `snapshot` se envía inmediatamente; el scheduler comprueba cada segundo y envía uno nuevo solo cuando algo ha cambiado. Cada 15 segundos se envía un comentario `: keep-alive`.

```
event: snapshot
data: {"scheduler_id":"jobs","generated_at":"2026-12-20T10:05:00Z","scheduled":[{"id":"email-42","future":"2026-12-20T10:10:00Z","payload":{"to":"user@example.com"},"labels":["email"]}],"inflight":[],"scheduled_meta":{"page":1,"per_page":25,"total":1,"total_pages":1},"inflight_meta":{"page":1,"per_page":25,"total":0,"total_pages":0},"health":{"status":"ok","ready":true,"scheduled":1,"inflight":0,"scheduler_id":"jobs"}}
```

Los campos de `data` son los de la lista de tareas más `scheduler_id`, `generated_at` y `health` (cuyos contadores son los de la página devuelta).

## Errores

Los errores se devuelven antes de que empiece el stream, como en [Listar tareas](/es/docs/scheduler/v1/api-reference/list-tasks/): `400 validation_error`, `404 not_found`.
