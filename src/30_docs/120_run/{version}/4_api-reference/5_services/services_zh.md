# 服务

服务就是 registry 中的一个 repository：`<project-id>/<app>`。第一次完整的 push 会在其第一段所指的项目中创建该服务；`POST /api/service/create` 可以在没有镜像的情况下创建它。

## 列出服务

```http
GET /api/services
Host: run.hola.cloud
```

```bash
curl "https://run.hola.cloud/api/services" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

返回 `{"services": [...]}`，包含调用方项目的服务，每个服务的格式见下文。`GET /api/services/summary` 以精简形式返回同一列表。

## 获取服务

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

- `desired_config` 是下一次部署将使用的配置；每个部署都保存一份创建时所用配置的副本。
- 部署的 `status` 为 `queued`、`starting`、`running`、`retired`（已被更新的部署取代）、`failed` 或 `stopped`。
- `secret_env` 列出 secret 的名称，从不返回其值；当 secret 在当前活动部署之后发生变化时，`secrets_pending` 为 `true`。

属于其他项目的 repository 返回 `403`；不存在的返回 `404`。

## 创建服务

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

返回使用默认配置的新服务；如果已存在则返回 `409`。在第一次 push 之前，服务没有镜像。
