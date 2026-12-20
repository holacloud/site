# Ciclo de vida de las tareas

Una tarea está *programada* hasta que llega su hora, *en curso* mientras un worker tiene su lease, y desaparece cuando se confirma.

```
enqueue ──▶ scheduled ──(time comes, reserve)──▶ in flight ──(DELETE)──▶ done
               ▲                                     │
               └──────────(lease expires)────────────┘
```

Los ejemplos usan el scheduler `jobs` y una API key del proyecto; consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

## Encolar

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"id": "report-7", "future": "2026-12-21T08:00:00Z", "payload": {"report": 7}, "labels": ["reports"]}'
```

- `id` (obligatorio): único en el scheduler mientras la tarea exista; un duplicado recibe `409 task_already_exists`.
- `future` (hora RFC 3339) o `delay` (duración de Go como `90s`, `5m`, `2h`): exactamente uno de los dos.
- `payload` (opcional): cualquier valor JSON, que se devuelve tal cual.
- `labels` (opcional): hasta 16 cadenas de hasta 64 caracteres.

Respuesta: `202 Accepted`, cuerpo vacío.

## Reservar

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/reserve" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"worktime": "2m"}'
```

La tarea disponible más antigua pasa a en curso con un lease de `worktime`. Si no hay ninguna disponible, la petición espera hasta `worktime` y luego responde `204 No Content`, así que un worker puede llamarla en bucle.

```json
{"id": "report-7", "payload": {"report": 7}, "lease_expires_at": "2026-12-21T08:02:00Z", "labels": ["reports"]}
```

## Extender el lease

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/report-7/extend" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"extension": "1m"}'
```

La extensión se suma a la caducidad actual. Respuesta: `{"lease_expires_at": "2026-12-21T08:03:00Z"}`. Una tarea que no está en curso (nunca reservada, o con el lease ya caducado) responde `404 task_not_found`.

## Confirmar o cancelar

```bash
curl -X DELETE "https://scheduler.hola.cloud/schedulers/jobs/tasks/report-7" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Respuesta `204 No Content`. La misma llamada elimina una tarea que todavía está programada, así que también sirve para cancelar tareas pendientes.

## Reprogramar

Mueve una tarea programada a otra hora sin borrarla:

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/report-7/reschedule" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"delay": "15m"}'
```

Envía `future` o `delay`. Respuesta `204 No Content`. Una tarea en curso no se puede reprogramar (`409 task_in_flight`).

## Listar y filtrar

```bash
curl "https://scheduler.hola.cloud/schedulers/jobs/tasks?label=reports&scheduled_per_page=50" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

La respuesta tiene dos listas paginadas, `scheduled` e `inflight`, cada una con sus propios parámetros de página (`scheduled_page`, `scheduled_per_page`, `inflight_page`, `inflight_per_page`; 25 por página por defecto, 100 como máximo). `label` deja las tareas con esa etiqueta; `search` busca en el id, las etiquetas o el payload. Consulta [Listar tareas](/es/docs/scheduler/v1/api-reference/list-tasks/).

## Stream de snapshots

```bash
curl -N "https://scheduler.hola.cloud/schedulers/jobs/tasks/stream" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Un stream de Server-Sent Events: un evento `snapshot` inmediatamente y luego cada vez que cambian las tareas (se comprueba cada segundo), más un comentario keep-alive cada 15 segundos. Acepta los mismos parámetros que la lista de tareas.

```
event: snapshot
data: {"scheduler_id":"jobs","generated_at":"2026-12-21T07:59:00Z","scheduled":[{"id":"report-7","future":"2026-12-21T08:00:00Z","payload":{"report":7},"labels":["reports"]}],"inflight":[],"scheduled_meta":{"page":1,"per_page":25,"total":1,"total_pages":1},"inflight_meta":{"page":1,"per_page":25,"total":0,"total_pages":0},"health":{"status":"ok","ready":true,"scheduled":1,"inflight":0,"scheduler_id":"jobs"}}
```

## Garantías de entrega

- Al menos una vez: una tarea cuyo lease caduca se entrega de nuevo, así que haz tus workers idempotentes o extiende el lease mientras trabajan.
- Las tareas viven en memoria. Si el servicio se reinicia, se pierden las tareas programadas y las que están en curso.
