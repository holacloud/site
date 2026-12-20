# Scheduler

Scheduler es una cola de tareas diferidas con leases. Encolas una tarea con un payload JSON y una hora (`future` o `delay`); cuando llega esa hora, un worker reserva la tarea durante una ventana de trabajo, la procesa y la confirma. Si el worker no la confirma a tiempo, la tarea vuelve a la cola y otro worker puede tomarla.

La API se sirve en `https://scheduler.hola.cloud`, a través de Glue, y cada llamada necesita una credencial de un proyecto:

```bash
curl "https://scheduler.hola.cloud/schedulers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Conceptos

- **Scheduler**: una cola con nombre (`jobs`, `emails`...). Los schedulers pertenecen al proyecto de la credencial: cada proyecto tiene su propio espacio de nombres, así que dos proyectos pueden tener cada uno un scheduler `jobs` sin ver nunca las tareas del otro. Cada proyecto tiene además un scheduler `default`, que se crea en el primer uso y no se puede borrar.
- **Tarea**: un `id` (único en su scheduler), un `payload` JSON opcional, hasta 16 `labels` y la hora a la que queda disponible.
- **Lease**: reservar una tarea la pasa a *en curso* durante `worktime`. Confírmala (`DELETE`) para terminarla, extiende el lease si necesitas más tiempo, o deja que caduque y la tarea se entregará de nuevo (al menos una vez).

## Límites

- Los schedulers y las tareas se guardan **en memoria**: si el servicio se reinicia, se pierden. Usa Scheduler para trabajo diferido de corta duración que puedas volver a encolar, no como almacenamiento duradero.
- No hay tareas recurrentes (cron): cada tarea se entrega una vez por lease. Para repetir un trabajo, encola una tarea nueva o reprográmala.
- Scheduler no llama a tu código: tus workers consultan `POST /schedulers/{id}/tasks/reserve`.

## En esta sección

- [Primeros pasos](/es/docs/scheduler/v1/primeros-pasos/): crea un scheduler, encola, reserva y confirma una tarea.
- [Administrando schedulers](/es/docs/scheduler/v1/administrando-schedulers/): lista, actualiza y borra schedulers.
- [Ciclo de vida de las tareas](/es/docs/scheduler/v1/ciclo-de-vida-tareas/): estados, leases, reprogramación y el stream SSE.
- [Referencia de la API](/es/docs/scheduler/v1/api-reference/): todos los endpoints.

La autenticación es la misma que en todos los servicios: consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).
