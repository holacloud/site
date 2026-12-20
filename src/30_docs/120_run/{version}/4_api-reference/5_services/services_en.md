# Services

A service is a repository of the registry, `<project-id>/<app>`. The first complete push creates it in the project of its first segment; `POST /api/service/create` creates it without an image.

## List services

```http
GET /api/services
Host: run.hola.cloud
```

```bash
curl "https://run.hola.cloud/api/services" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Returns `{"services": [...]}` with the services of the caller's project, each one in the format below. `GET /api/services/summary` returns the same list in a compact form.

## Get a service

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

- `desired_config` is the configuration the next deployment will use; each deployment keeps a copy of the one it was created with.
- A deployment `status` is `queued`, `starting`, `running`, `retired` (replaced by a newer one), `failed` or `stopped`.
- `secret_env` lists the names of the secrets, never their values; `secrets_pending` is `true` when they changed after the active deployment.

A repository of another project answers `403`; one that does not exist, `404`.

## Create a service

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

Returns the new service with the default configuration, or `409` if it already exists. The service has no image until the first push.
