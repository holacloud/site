# Config

Config guarda dos tipos de documentos JSON en `https://config.hola.cloud`:

- **Configs del proyecto** (`/v0/configs`): documentos de entradas con nombre que pertenecen a un proyecto, para los ajustes de tus aplicaciones. Usa un proyecto por entorno, y cada entorno lee sus propias configs.
- **Preferencias de usuario** (`/v1/config`): un objeto JSON libre por usuario, como los ajustes de una interfaz. Solo una sesión de usuario puede leerlo o cambiarlo.

## Credenciales

| API | Credenciales | Permisos |
|---|---|---|
| `/v0/configs` | API key del proyecto, sesión de la consola con `X-Project`, credencial de workload | Cualquier identidad del proyecto lee; crear, modificar y borrar requiere el rol owner (`403 forbidden`). Sin proyecto: `403 project_required`. |
| `/v1/config` | Solo la sesión de la consola, con o sin `X-Project` | El documento del usuario de la sesión, el mismo en todos los proyectos. Las API keys y las credenciales de workload reciben `403 user_required`. |

```bash
curl "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

## Configs del proyecto

Una config tiene un `id` generado, el `project_id` de la credencial que la creó y `entries`: un mapa de un nombre a `value` (un string), `description` e `isSecret`.

```json
{
  "id": "3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c",
  "project_id": "project-123",
  "entries": {
    "database.host": {"description": "Primary database", "value": "db.example.com", "isSecret": false},
    "feature.newCheckout": {"description": "Enable the new checkout", "value": "true", "isSecret": false}
  }
}
```

- `isSecret` solo se guarda con la entrada: el valor se devuelve tal cual a cualquier identidad del proyecto.
- Las entradas de una config no se pueden cambiar: `PATCH` solo acepta `name` y `description`, que no forman parte de la config. Para cambiar un valor, crea una config nueva y borra la antigua.
- Las configs de otros proyectos responden `404`.

## Preferencias de usuario

`GET /v1/config` devuelve el objeto del usuario de la sesión (`{}` la primera vez); `PATCH /v1/config` fusiona un objeto JSON en él.

```bash
curl "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## API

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

Empieza por [Primeros pasos](/es/docs/config/v1/primeros-pasos/) o ve a la [referencia de la API](/es/docs/config/v1/api-reference/).
