# 部署

使用当前活动部署的镜像（或最后推送的镜像）和当前的**期望**配置创建新部署。这就是控制台中 **Deploy changes** 所做的事情。推送镜像也会触发部署，因此只有在应用配置更改时才需要调用它。

## 请求

```http
POST /api/service/deploy
Host: run.hola.cloud
```

```bash
curl -X POST "https://run.hola.cloud/api/service/deploy" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"repository": "project-123/my-app"}'
```

## 响应

已进入队列的部署：

```json
{
  "id": "0b7d2e9c4a1f4e6d8c3b5a7f9e1d2c4b",
  "digest": "sha256:3b5e8c1f0a9d4e7b6c2f1a0d9e8b7c6a5f4e3d2c1b0a9f8e7d6c5b4a3f2e1d0c",
  "reference": "latest",
  "config": {"internal_port": 8080, "cpus": 0.5, "memory_bytes": 536870912, "image_quota_bytes": 0, "env": {"LOG_LEVEL": "debug"}, "files": [], "volumes": [], "startup_timeout_seconds": 60, "stability_seconds": 3, "drain_seconds": 30},
  "status": "queued",
  "error": "",
  "created_at": "2026-12-01T11:00:00Z",
  "started_at": null,
  "container_id": "",
  "target": ""
}
```

部署从 `starting` 进入 `running`。在新部署接受内部端口上的 TCP 连接并在 `stability_seconds` 内保持健康之前，上一个部署会继续提供服务；如果失败，其 `status` 变为 `failed` 并带有 `error`，上一个部署保持活动。可以用 `GET /api/service` 或 `GET /api/service/stream` 跟踪进度。

| 状态码 | 说明 |
|------|-------------|
| `200` | 部署已进入队列 |
| `404` | 服务不存在 |
| `409` | 服务已暂停，或尚无镜像 |
