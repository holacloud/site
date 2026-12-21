# Administrando schedulers

Un scheduler es una cola con nombre de tu proyecto. Su id lo eliges tú y solo es único dentro del proyecto: otro proyecto puede tener un scheduler con el mismo id.

Todos los ejemplos usan una API key del proyecto; consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

## Crear

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"id": "emails", "display_name": "Emails", "description": "Outgoing email jobs"}'
```

- `id` (obligatorio): hasta 64 letras, dígitos, `-` o `_`.
- `display_name` (opcional, hasta 128 caracteres) y `description` (opcional, hasta 512 caracteres).

Respuesta `201 Created` con el scheduler, o `409 conflict` si el id ya existe en el proyecto.

## El scheduler por defecto

Cada proyecto tiene un scheduler llamado `default`. Se crea en el primer uso (al listar los schedulers o al llamar a `/schedulers/default/...`) y no se puede borrar.

## Listar

```bash
curl "https://scheduler.hola.cloud/schedulers?search=mail" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

`search` (o `q`) es opcional y busca en el id, el nombre visible o la descripción, sin distinguir mayúsculas.

```json
{
  "default_scheduler_id": "default",
  "schedulers": [
    {
      "id": "emails",
      "project_id": "project-123",
      "ready": true,
      "scheduled": 3,
      "inflight": 1,
      "display_name": "Emails",
      "description": "Outgoing email jobs",
      "created_at": "2026-12-20T10:00:00Z",
      "updated_at": "2026-12-20T10:00:00Z"
    }
  ]
}
```

Solo se listan los schedulers de tu proyecto. `scheduled` e `inflight` son el número actual de tareas.

## Obtener

```bash
curl "https://scheduler.hola.cloud/schedulers/emails" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Devuelve `{"scheduler": {...}}`, o `404 not_found`.

## Actualizar

`PATCH` y `PUT` se comportan igual: envía los campos que quieras cambiar.

```bash
curl -X PATCH "https://scheduler.hola.cloud/schedulers/emails" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"display_name": "Transactional emails"}'
```

Solo pueden cambiar `display_name` y `description`; una cadena vacía los borra. El id no se puede renombrar.

## Salud

```bash
curl "https://scheduler.hola.cloud/schedulers/emails/health" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"status": "ok", "ready": true, "scheduled": 3, "inflight": 1, "scheduler_id": "emails"}
```

## Borrar

```bash
curl -X DELETE "https://scheduler.hola.cloud/schedulers/emails" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Respuesta `204 No Content`. El scheduler y todas sus tareas (programadas y en curso) se descartan. Borrar `default` devuelve `400 validation_error`.
