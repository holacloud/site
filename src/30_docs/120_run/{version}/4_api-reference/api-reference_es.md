# Referencia de API de Run

Run se sirve en `https://run.hola.cloud`: la API del servicio bajo `/api/*` (la que usa la consola) y el registry Docker bajo `/v2/*`. Un servicio se identifica por su repositorio, `<project-id>/<app>`, que se pasa como `repository` en la query string o en el cuerpo JSON.

## Autenticación

Las peticiones pasan por Glue, que acepta una API key del proyecto (cabeceras `Api-Key` y `Api-Secret`), una sesión de la consola con `X-Project: <project-id>` o una credencial de workload, y reenvía a Run una identidad firmada. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

```bash
curl "https://run.hola.cloud/api/services" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

- Cada llamada actúa sobre el proyecto de la identidad: los listados solo muestran sus servicios, y todo `repository` que nombre la petición debe pertenecerle (si no, `403`).
- Las lecturas (`GET`) están permitidas a cualquier identidad del proyecto; los cambios necesitan el rol owner.
- Sin credenciales `/api/*` responde `401`; una identidad sin proyecto recibe `403 project_required`.
- El registry acepta la misma API key como usuario y contraseña: `docker login run.hola.cloud -u "$HOLA_API_KEY" -p "$HOLA_API_SECRET"`.

Los errores de autenticación usan el formato de la plataforma `{"error": {"code", "message", "hint"}}`. Los errores de la propia API del servicio son `{"error": "<mensaje>"}`: `400` petición no válida, `404` servicio o despliegue inexistente, `409` conflicto (servicio suspendido, todavía sin imagen, imagen en uso).

## Servicios

| Método | Ruta | Descripción |
|--------|------|-------------|
| `GET` | `/api/services` | [Lista los servicios del proyecto](/es/docs/run/v1/api-reference/services/) |
| `GET` | `/api/service?repository=` | [Obtiene un servicio](/es/docs/run/v1/api-reference/services/): configuración, despliegues y eventos |
| `GET` | `/api/services/summary` | Estado compacto de todos los servicios |
| `GET` | `/api/service/summary?repository=` | Estado compacto de un servicio |
| `POST` | `/api/service/create` | [Crea un servicio sin subir una imagen](/es/docs/run/v1/api-reference/services/) |
| `PUT` | `/api/service/config` | [Guarda la configuración deseada](/es/docs/run/v1/api-reference/service-config/) |
| `PUT` | `/api/service/secrets?repository=` | [Define secretos](/es/docs/run/v1/api-reference/service-config/) |
| `DELETE` | `/api/service/secrets?repository=&key=` | [Elimina un secreto](/es/docs/run/v1/api-reference/service-config/) |
| `POST` | `/api/service/deploy` | [Despliega la configuración deseada](/es/docs/run/v1/api-reference/deploy/) |
| `POST` | `/api/service/rollback` | [Vuelve a un despliegue anterior](/es/docs/run/v1/api-reference/rollback-image/) |
| `POST` | `/api/service/stop` | [Suspende el servicio](/es/docs/run/v1/api-reference/stop-container/) |
| `POST` | `/api/service/resume` | [Reactiva un servicio suspendido](/es/docs/run/v1/api-reference/stop-container/) |

## Imágenes y volúmenes

| Método | Ruta | Descripción |
|--------|------|-------------|
| `GET` | `/api/service/images?repository=` | Imágenes del repositorio, con `usage_bytes` y `quota_bytes` |
| `DELETE` | `/api/service/image?repository=&digest=` | Borra una imagen (todos sus tags); `409` si la usa un despliegue |
| `GET` | `/api/service/volume-backups?repository=&volume_id=` | Lista las copias de seguridad de un volumen |
| `PUT` | `/api/service/volume-backup-config` | Política de copias de un volumen: `{"repository", "volume_id", "schedule", "keep"}`, `schedule` es `off`, `hourly`, `daily`, `weekly` o `monthly` |
| `POST` | `/api/service/volume-backup` | Hace ahora una copia de un volumen: `{"repository", "volume_id"}` |
| `POST` | `/api/service/volume-restore` | Restaura una copia: `{"repository", "volume_id", "backup_id"}` |

## Actualizaciones en vivo y capacidades

| Método | Ruta | Descripción |
|--------|------|-------------|
| `GET` | `/api/service/stream?repository=` | Server-Sent Events: el servicio completo en cada cambio |
| `GET` | `/api/services/stream` | Server-Sent Events: los resúmenes de los servicios del proyecto en cada cambio |
| `GET` | `/api/capabilities` | Funciones del nodo (cuota de volúmenes, envío de logs, perfil de seguridad de los contenedores) |

## Registry

| Método | Ruta | Descripción |
|--------|------|-------------|
| `GET` | `/v2/` | Comprobación de versión del [Docker Registry v2](/es/docs/run/v1/api-reference/docker-registry/) |
| `HEAD`, `GET` | `/v2/<repository>/manifests/<reference>` | Comprueba o descarga un manifest |
| `HEAD`, `GET` | `/v2/<repository>/blobs/<digest>` | Comprueba o descarga un blob |
| `POST`, `PATCH`, `PUT` | `/v2/<repository>/blobs/uploads/...` | Sube un blob |
| `PUT` | `/v2/<repository>/manifests/<reference>` | Sube un manifest: un push completo despliega el servicio |

## Públicos

| Método | Ruta | Descripción |
|--------|------|-------------|
| `GET` | `/version` | [Versión de Run](/es/docs/run/v1/api-reference/get-version/) |
| `GET` | `/openapi.json` | [Especificación OpenAPI](/es/docs/run/v1/api-reference/openapi/) |

Cambiar el proyecto de un servicio (`/api/service/project`) está reservado al operador de la plataforma.
