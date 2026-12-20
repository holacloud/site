# Servicios

Un servicio es un repositorio del registry, `<project-id>/<app>`. El primer push completo lo crea en el proyecto de su primer segmento; `POST /api/service/create` lo crea sin imagen.

## Listar servicios

```http
GET /api/services
Host: run.hola.cloud
```

```bash
curl "https://run.hola.cloud/api/services" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Devuelve `{"services": [...]}` con los servicios del proyecto del llamante, cada uno en el formato de abajo. `GET /api/services/summary` devuelve la misma lista en forma compacta.

## Obtener un servicio

```http
GET /api/service?repository=<project-id>/<app>
Host: run.hola.cloud
```

```bash
curl "https://run.hola.cloud/api/service?repository=project-123/my-app" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{
  "repository": "project-123/my-app",
  "suspended": false,
  "project_id": "project-123",
  "desired_config": {
    "internal_port": 8080,
    "cpus": 0.5,
    "memory_bytes": 536870912,
    "image_quota_bytes": 0,
    "env": {"LOG_LEVEL": "info"},
    "files": [],
    "volumes": [],
    "startup_timeout_seconds": 60,
    "stability_seconds": 3,
    "drain_seconds": 30
  },
  "active_deployment_id": "9f2c4e1ab7d34c0e8a51f6b2d9e07c13",
  "deployments": [
    {
      "id": "9f2c4e1ab7d34c0e8a51f6b2d9e07c13",
      "digest": "sha256:3b5e8c1f0a9d4e7b6c2f1a0d9e8b7c6a5f4e3d2c1b0a9f8e7d6c5b4a3f2e1d0c",
      "reference": "latest",
      "config": {"internal_port": 8080, "cpus": 0.5, "memory_bytes": 536870912, "image_quota_bytes": 0, "env": {"LOG_LEVEL": "info"}, "files": [], "volumes": [], "startup_timeout_seconds": 60, "stability_seconds": 3, "drain_seconds": 30},
      "status": "running",
      "error": "",
      "created_at": "2026-12-01T10:00:00Z",
      "started_at": "2026-12-01T10:00:04Z",
      "container_id": "c0ffee12ab34",
      "target": "http://127.0.0.1:32768"
    }
  ],
  "events": [
    {"id": "5d1e0b7c2a9f4e3d8c6b1a0f9e8d7c6b", "type": "running", "deployment_id": "9f2c4e1ab7d34c0e8a51f6b2d9e07c13", "created_at": "2026-12-01T10:00:07Z"}
  ],
  "secret_env": ["DATABASE_URL"]
}
```

- `desired_config` es la configuración que usará el próximo despliegue; cada despliegue guarda una copia de aquella con la que se creó.
- El `status` de un despliegue es `queued`, `starting`, `running`, `retired` (sustituido por uno más nuevo), `failed` o `stopped`.
- `secret_env` lista los nombres de los secretos, nunca sus valores; `secrets_pending` es `true` cuando cambiaron después del despliegue activo.

Un repositorio de otro proyecto responde `403`; uno que no existe, `404`.

## Crear un servicio

```http
POST /api/service/create
Host: run.hola.cloud
```

```bash
curl -X POST "https://run.hola.cloud/api/service/create" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"repository": "project-123/my-app"}'
```

Devuelve el servicio nuevo con la configuración por defecto, o `409` si ya existe. El servicio no tiene imagen hasta el primer push.
