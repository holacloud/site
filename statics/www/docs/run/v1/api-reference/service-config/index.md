# Service Configuration

Saving the configuration changes the **desired** configuration of the service: the running deployment keeps its own until you [deploy](/docs/run/v1/api-reference/deploy/) or push a new image.

## Save the configuration

```http
PUT /api/service/config
Host: run.hola.cloud
```

The body has the `repository` and the whole `config`. Fields you omit take their default values, not the current ones: read the service first (`GET /api/service`), change `desired_config` and send it back.

```bash
curl -X PUT "https://run.hola.cloud/api/service/config" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{
    "repository": "project-123/my-app",
    "config": {
      "internal_port": 8080,
      "cpus": 0.5,
      "memory_bytes": 536870912,
      "env": {"LOG_LEVEL": "debug"},
      "files": [{"path": "/etc/my-app/config.yaml", "content": "debug: true\n"}],
      "volumes": [{"name": "data", "path": "/data", "size_bytes": 1073741824}],
      "startup_timeout_seconds": 60,
      "stability_seconds": 3,
      "drain_seconds": 30
    }
  }'
```

| Field | Default | Description |
|-------|---------|-------------|
| `internal_port` | `8080` | Port the container listens on (`PORT` is set to it) |
| `cpus` | `0.5` | CPU limit |
| `memory_bytes` | `536870912` | Memory limit (at least 6 MiB) |
| `image_quota_bytes` | `0` | Image storage quota of the repository (`0`: no limit) |
| `env` | `{}` | Environment variables |
| `files` | `[]` | Configuration files, mounted read-only: `path`, `content` (up to 4 MiB) |
| `volumes` | `[]` | Volumes: `name`, `path`, `size_bytes`, `read_only` |
| `startup_timeout_seconds` | `60` | How long the new deployment may take to accept TCP (1 to 3600) |
| `stability_seconds` | `3` | How long it must stay healthy before replacing the previous one (0 to 300) |
| `drain_seconds` | `30` | Time given to the previous deployment to finish its requests (0 to 300) |

Files and volumes get an `id` from the server; keep it when you send them back, and omit it for new ones. Unknown fields are rejected with `400`. The response is the updated service.

## Secrets

Secrets are environment variables whose values are never returned (the service only shows their names in `secret_env`). They are injected when a container is created, so they reach the running service with the next deployment.

```bash
curl -X PUT "https://run.hola.cloud/api/service/secrets?repository=project-123/my-app" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"secret": {"DATABASE_URL": "postgres://user:password@db:5432/app"}}'
```

```bash
curl -X DELETE "https://run.hola.cloud/api/service/secrets?repository=project-123/my-app&key=DATABASE_URL" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

A secret cannot have the name of a variable of `env` (`409`). Both calls return the service.
