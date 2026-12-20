# Primeros pasos

Esta guía crea un scheduler, encola una tarea diferida, la reserva como lo haría un worker y la confirma.

## Requisitos previos

- Una API key del proyecto (consola: **proyecto > API keys**), exportada como variables de entorno:

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

- [curl](https://curl.se/).

Todas las peticiones siguientes envían las cabeceras `Api-Key` y `Api-Secret`. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/) para sesiones y credenciales de workload.

## 1. Crea un scheduler

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"id": "jobs", "display_name": "Background jobs"}'
```

Respuesta `201 Created`:

```json
{
  "scheduler": {
    "id": "jobs",
    "project_id": "project-123",
    "ready": true,
    "scheduled": 0,
    "inflight": 0,
    "display_name": "Background jobs",
    "created_at": "2026-12-20T10:00:00Z",
    "updated_at": "2026-12-20T10:00:00Z"
  }
}
```

El scheduler pertenece al proyecto de la API key. También puedes saltarte este paso y usar el scheduler `default` que tiene cada proyecto.

## 2. Encola una tarea

Esta tarea queda disponible dentro de 10 segundos:

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"id": "email-42", "delay": "10s", "payload": {"to": "user@example.com"}, "labels": ["email"]}'
```

Respuesta: `202 Accepted` con el cuerpo vacío. Usa `future` (una hora RFC 3339) en lugar de `delay` para fijar una hora absoluta.

## 3. Lista las tareas

```bash
curl "https://scheduler.hola.cloud/schedulers/jobs/tasks" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{
  "scheduled": [
    {"id": "email-42", "future": "2026-12-20T10:00:10Z", "payload": {"to": "user@example.com"}, "labels": ["email"]}
  ],
  "inflight": [],
  "scheduled_meta": {"page": 1, "per_page": 25, "total": 1, "total_pages": 1},
  "inflight_meta": {"page": 1, "per_page": 25, "total": 0, "total_pages": 0}
}
```

## 4. Reserva la tarea

Un worker pide la siguiente tarea disponible y un lease de `worktime`:

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/reserve" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"worktime": "30s"}'
```

Si todavía no hay ninguna tarea disponible, la petición espera hasta `worktime` a que aparezca una. Respuesta `200 OK`:

```json
{
  "id": "email-42",
  "payload": {"to": "user@example.com"},
  "lease_expires_at": "2026-12-20T10:00:40Z",
  "labels": ["email"]
}
```

Si no queda ninguna disponible en ese tiempo, la respuesta es `204 No Content`.

## 5. Confirma la tarea

Cuando el trabajo esté hecho, borra la tarea antes de que caduque el lease:

```bash
curl -X DELETE "https://scheduler.hola.cloud/schedulers/jobs/tasks/email-42" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Respuesta: `204 No Content`. Si no la confirmas, la tarea vuelve a la cola cuando caduca el lease.

## Siguientes pasos

- [Administrando schedulers](/es/docs/scheduler/v1/administrando-schedulers/)
- [Ciclo de vida de las tareas](/es/docs/scheduler/v1/ciclo-de-vida-tareas/): extiende leases, reprograma y recibe snapshots por stream.
- [Referencia de la API](/es/docs/scheduler/v1/api-reference/)
