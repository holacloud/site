# Referencia de la API de Config

URL base: `https://config.hola.cloud`

## Autenticación

Las credenciales van a Glue, que reenvía una identidad firmada a Config. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

| API | Credenciales | Permisos |
|---|---|---|
| `/v0/configs` | API key del proyecto, sesión de la consola con `X-Project`, credencial de workload | Cualquier identidad del proyecto lee; crear, modificar y borrar requiere el rol owner (`403 forbidden`). Sin proyecto: `403 project_required`. |
| `/v1/config` | Solo la sesión de la consola, con o sin `X-Project` | El documento del usuario de la sesión, el mismo en todos los proyectos. Las API keys y las credenciales de workload reciben `403 user_required`. |

```bash
curl "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Endpoints

| Método | Ruta | Descripción |
|--------|------|-------------|
| GET | `/v0/configs` | [Lista las configs del proyecto](/es/docs/config/v1/api-reference/list-configs/) |
| POST | `/v0/configs` | [Crea una config](/es/docs/config/v1/api-reference/create-config/) |
| GET | `/v0/configs/{config_id}` | [Obtiene una config](/es/docs/config/v1/api-reference/get-config/) |
| PATCH | `/v0/configs/{config_id}` | [Parchea una config](/es/docs/config/v1/api-reference/patch-config/): no cambia `entries` |
| DELETE | `/v0/configs/{config_id}` | [Borra una config](/es/docs/config/v1/api-reference/delete-config/) |
| GET | `/v1/config` | [Obtiene las preferencias del usuario](/es/docs/config/v1/api-reference/get-user-config/) |
| PATCH | `/v1/config` | [Fusiona en las preferencias del usuario](/es/docs/config/v1/api-reference/update-user-config/) |
| GET | `/openapi.json` | [Especificación OpenAPI](/es/docs/config/v1/api-reference/openapi/), sin credenciales |
| GET | `/version` | [Versión del servicio](/es/docs/config/v1/api-reference/version/), sin credenciales |

## Errores

Los errores de autenticación y de permisos usan el formato de la plataforma:

```json
{"error": {"code": "user_required", "message": "this endpoint stores the preferences of a user", "hint": "call it with a user session; project configs are under /v0/configs"}}
```

Una config que no existe es `404` con `{"error": {"name": "NotFound", "message": "Config not found"}}`.

| Estado | Error | Causa |
|---|---|---|
| 400 | | Cuerpo JSON mal formado |
| 401 | `unauthenticated` | Sin credencial, o con una no válida |
| 403 | `project_required` | `/v0`: la credencial no tiene proyecto |
| 403 | `forbidden` | `/v0`: no es owner del proyecto (escrituras) |
| 403 | `user_required` | `/v1`: la credencial no es una sesión de usuario |
| 404 | `NotFound` | La config no existe o pertenece a otro proyecto |
| 500 | | Un cuerpo que no encaja con los tipos, como un `value` que no es string, o un cuerpo vacío |
