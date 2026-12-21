# Referencia de la API de Scheduler

URL base: `https://scheduler.hola.cloud`

| Método | Ruta | Descripción |
|--------|------|-------------|
| GET | [/schedulers](/es/docs/scheduler/v1/api-reference/list-schedulers/) | Lista los schedulers del proyecto |
| POST | [/schedulers](/es/docs/scheduler/v1/api-reference/create-scheduler/) | Crea un scheduler |
| GET | [/schedulers/{scheduler-id}](/es/docs/scheduler/v1/api-reference/get-scheduler/) | Obtiene un scheduler |
| PATCH | [/schedulers/{scheduler-id}](/es/docs/scheduler/v1/api-reference/patch-scheduler/) | Actualiza un scheduler |
| PUT | [/schedulers/{scheduler-id}](/es/docs/scheduler/v1/api-reference/update-scheduler/) | Actualiza un scheduler (igual que PATCH) |
| DELETE | [/schedulers/{scheduler-id}](/es/docs/scheduler/v1/api-reference/delete-scheduler/) | Borra un scheduler y sus tareas |
| GET | [/schedulers/{scheduler-id}/health](/es/docs/scheduler/v1/api-reference/scheduler-health/) | Número de tareas de un scheduler |
| POST | [/schedulers/{scheduler-id}/tasks](/es/docs/scheduler/v1/api-reference/enqueue-task/) | Encola una tarea |
| GET | [/schedulers/{scheduler-id}/tasks](/es/docs/scheduler/v1/api-reference/list-tasks/) | Lista las tareas programadas y en curso |
| GET | [/schedulers/{scheduler-id}/tasks/stream](/es/docs/scheduler/v1/api-reference/task-stream/) | Stream SSE de snapshots de tareas |
| POST | [/schedulers/{scheduler-id}/tasks/reserve](/es/docs/scheduler/v1/api-reference/reserve-task/) | Reserva la siguiente tarea disponible |
| DELETE | [/schedulers/{scheduler-id}/tasks/{task-id}](/es/docs/scheduler/v1/api-reference/acknowledge-task/) | Confirma (o cancela) una tarea |
| POST | [/schedulers/{scheduler-id}/tasks/{task-id}/extend](/es/docs/scheduler/v1/api-reference/extend-lease/) | Extiende el lease de una tarea en curso |
| POST | [/schedulers/{scheduler-id}/tasks/{task-id}/reschedule](/es/docs/scheduler/v1/api-reference/reschedule-task/) | Mueve una tarea programada a otra hora |
| GET | [/openapi.json](/es/docs/scheduler/v1/api-reference/openapi/) | Documento OpenAPI (público) |

## Autenticación

Todos los endpoints bajo `/schedulers` necesitan una credencial de un proyecto, enviada a través de Glue: una API key del proyecto (cabeceras `Api-Key` y `Api-Secret`), una sesión de la consola con `X-Project` o una credencial de workload. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

```bash
curl "https://scheduler.hola.cloud/schedulers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

- Las peticiones actúan sobre el proyecto de la credencial. `{scheduler-id}` se resuelve en ese proyecto: los schedulers de otros proyectos responden `404`.
- Las lecturas (`GET`, incluido el stream) necesitan cualquier identidad del proyecto. Todo lo demás, incluidos reserve, extend, reschedule y la confirmación, necesita el rol owner, que hoy tienen todos los miembros y todas las API keys del proyecto.
- `/openapi.json` es público.

## Errores

Los errores de autenticación usan el formato de la plataforma:

```json
{"error": {"code": "project_required", "message": "schedulers belong to a project and none was selected", "hint": "use a project API key, or send the X-Project header with a project you belong to", "docs_url": "https://hola.cloud/docs/projects"}}
```

| Estado | Código | Significado |
|--------|--------|-------------|
| 401 | `unauthenticated` | Sin credencial, o con una credencial no válida |
| 403 | `project_required` | La credencial no tiene proyecto (una sesión sin `X-Project`) |
| 403 | `forbidden` | Quien llama no es owner del proyecto |

El resto de errores son `{"code": "...", "message": "..."}`:

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `invalid_json` | El cuerpo no es JSON válido |
| 400 | `validation_error` | Falta un campo o parámetro, o no es válido |
| 400 | `invalid_lease` | La extensión del lease no es positiva |
| 404 | `not_found` | El scheduler no existe en el proyecto |
| 404 | `task_not_found` | La tarea no existe (o no está en curso, en extend) |
| 409 | `conflict` | Ya existe un scheduler con ese id |
| 409 | `task_already_exists` | Ya existe una tarea con ese id en el scheduler |
| 409 | `task_in_flight` | La tarea tiene un lease activo y no se puede reprogramar |
| 500 | `internal_error` | Error inesperado |
