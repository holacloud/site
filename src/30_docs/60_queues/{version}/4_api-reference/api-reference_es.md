# Referencia de la API de Colas

URL base: `https://queues.hola.cloud`

## Autenticación

Envía las cabeceras de una API key del proyecto, `Api-Key` y `Api-Secret`, o usa una sesión de la consola con `X-Project: <project-id>`. El código que se ejecuta en HolaCloud puede usar su credencial de workload (`Authorization: Bearer ...`). Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

```bash
curl "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Todos los endpoints `/v1` actúan sobre el proyecto del llamante, y los nombres de las colas solo son únicos dentro de un proyecto. Listar e inspeccionar colas y clientes requiere una identidad del proyecto; crear, borrar, escribir y leer requiere el rol owner (hoy todos los miembros y todas las API keys del proyecto).

## Endpoints

| Método | Ruta | Descripción |
|--------|------|-------------|
| POST | `/v1/queues` | [Crear una cola](/es/docs/queues/v1/api-reference/create-queue/) |
| GET | `/v1/queues` | [Listar colas](/es/docs/queues/v1/api-reference/list-queues/) |
| GET | `/v1/queues/{name}` | [Obtener una cola](/es/docs/queues/v1/api-reference/get-queue/) |
| DELETE | `/v1/queues/{name}` | [Borrar una cola](/es/docs/queues/v1/api-reference/delete-queue/) (no implementado) |
| POST | `/v1/queues/{name}:write` | [Escribir mensajes](/es/docs/queues/v1/api-reference/write-messages/) |
| GET | `/v1/queues/{name}:read` | [Leer mensajes](/es/docs/queues/v1/api-reference/read-messages/) |
| GET | `/v1/clients` | [Listar clientes](/es/docs/queues/v1/api-reference/list-clients/) |
| GET | `/me` | [La identidad del llamante](/es/docs/queues/v1/api-reference/me/) |
| GET | `/release` | [Versión del servicio](/es/docs/queues/v1/api-reference/release/) (público) |
| GET | `/openapi.json` | [Especificación OpenAPI](/es/docs/queues/v1/api-reference/openapi/) (público) |

## Errores

Los errores de autenticación, de permisos y de validación tienen este cuerpo:

```json
{
  "error": {
    "code": "forbidden",
    "message": "only owners of the project can modify or consume its queues",
    "docs_url": "https://hola.cloud/docs/projects"
  }
}
```

| Estado | `code` | Cuándo |
|--------|--------|--------|
| 400 | `invalid_queue_name` | Nombre vacío, o un nombre con `/` |
| 401 | `unauthenticated` | Sin credenciales |
| 403 | `project_required` | Una sesión sin `X-Project` |
| 403 | `forbidden` | La acción requiere el rol owner |
| 409 | `queue_exists` | El proyecto ya tiene una cola con ese nombre |

Una cola desconocida responde `404` con `{"error": {"message": "queue 'jobs' does not exist", ...}}`.
