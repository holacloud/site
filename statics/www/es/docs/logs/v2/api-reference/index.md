# Referencia de la API de InstantLogs

URL base: `https://instantlogs.hola.cloud`

## Autenticación

Envía las cabeceras de una API key del proyecto, `Api-Key` y `Api-Secret`, o usa una sesión de la consola con `X-Project: <project-id>`. El código que se ejecuta en HolaCloud puede usar su credencial de workload (`Authorization: Bearer ...`). Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

```bash
curl "https://instantlogs.hola.cloud/v1/loggers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Los loggers pertenecen al proyecto de la identidad que los creó:

- Cualquier identidad del proyecto puede listar y leer sus loggers e ingerir en ellos.
- Crear y borrar loggers, y gestionar sus API keys y owners obsoletos, requiere el rol owner (hoy todos los miembros y todas las API keys del proyecto).
- Los loggers creados antes de que existieran los proyectos no tienen `project_id`: siguen disponibles para los usuarios de su lista `owners`, con una sesión y sin `X-Project`.

## Endpoints

| Método | Ruta | Descripción |
|--------|------|-------------|
| GET | `/v1/project/logger` | El [logger del proyecto](/es/docs/plataforma/logs-del-proyecto/) del llamante, creado si no existe |
| POST | `/v1/ingest` | Añade eventos al [logger del proyecto](/es/docs/plataforma/logs-del-proyecto/) |
| GET | `/v1/loggers` | [Listar loggers](/es/docs/logs/v1/api-reference/list-loggers/) |
| POST | `/v1/loggers` | [Crear un logger](/es/docs/logs/v1/api-reference/create-logger/) |
| GET | `/v1/loggers/{id}` | [Obtener un logger](/es/docs/logs/v1/api-reference/get-logger/) |
| DELETE | `/v1/loggers/{id}` | [Borrar un logger](/es/docs/logs/v1/api-reference/delete-logger/) |
| POST | `/v1/loggers/{id}/ingest` | [Ingerir logs](/es/docs/logs/v1/api-reference/ingest-logs/) |
| GET | `/v1/loggers/{id}/filter` | [Filtrar líneas](/es/docs/logs/v1/api-reference/filter-logs/) |
| GET | `/v1/loggers/{id}/events` | [Transmitir eventos](/es/docs/logs/v1/api-reference/stream-events/) |
| GET | `/v1/loggers/{id}/stats` | [Estadísticas del logger](/es/docs/logs/v1/api-reference/logger-stats/) |
| GET | `/v1/loggers/{id}/archive` | [Listar bloques archivados](/es/docs/logs/v1/api-reference/archive/) |
| GET | `/v1/loggers/{id}/archive/{block}` | [Descargar un bloque archivado](/es/docs/logs/v1/api-reference/archive/) |
| POST | `/v1/loggers/{id}/apiKeys` | [Crear una API key del logger](/es/docs/logs/v1/api-reference/create-logger-apikey/) (obsoleto) |
| DELETE | `/v1/loggers/{id}/apiKeys/{apiKey}` | [Borrar una API key del logger](/es/docs/logs/v1/api-reference/delete-logger-apikey/) (obsoleto) |
| POST | `/v1/loggers/{id}/owners` | [Añadir un owner](/es/docs/logs/v1/api-reference/add-owner/) (obsoleto) |
| DELETE | `/v1/loggers/{id}/owners/{ownerId}` | [Quitar un owner](/es/docs/logs/v1/api-reference/delete-owner/) (obsoleto) |

`GET /release` (la versión) y `GET /openapi.json` (la especificación OpenAPI) son públicos. `POST /v1/ingest/events` y `/v1/xadmin/...` están reservados a la plataforma.

## Errores

Los errores de autenticación y de permisos tienen este cuerpo:

```json
{
  "error": {
    "code": "project_required",
    "message": "this endpoint acts on a project and none was selected",
    "hint": "use a project API key, or send the X-Project header with a project you belong to"
  }
}
```

| Estado | `code` | Cuándo |
|--------|--------|--------|
| 401 | `unauthenticated` | Sin credenciales |
| 403 | `project_required` | Una sesión sin `X-Project` |
| 403 | `forbidden` | El logger pertenece a otro proyecto, o la acción requiere el rol owner |
| 403 | `logger_banned` | La plataforma bloqueó el logger: solo funciona `GET /v1/loggers/{id}` |

Un id de logger desconocido responde `500` con un mensaje que termina en `not found`.
