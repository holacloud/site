# 停止和恢复

## 暂停服务

```http
POST /api/service/stop
Host: run.hola.cloud
```

紧急停止：服务不再接收流量，其容器被删除，新的 push 和部署会被拒绝（`409`），直到服务被恢复。镜像、配置和卷都会保留。

```bash
curl -X POST "https://run.hola.cloud/api/service/stop" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"repository": "project-123/my-app"}'
```

返回 `"suspended": true` 的服务，没有 `active_deployment_id`，其运行中或待处理的部署变为 `stopped`。

## 恢复服务

```http
POST /api/service/resume
Host: run.hola.cloud
```

```bash
curl -X POST "https://run.hola.cloud/api/service/resume" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"repository": "project-123/my-app"}'
```

返回 `"suspended": false` 的服务。恢复不会启动容器：需要[部署](/zh/docs/run/v1/api-reference/deploy/)或推送镜像才能重新提供流量。
