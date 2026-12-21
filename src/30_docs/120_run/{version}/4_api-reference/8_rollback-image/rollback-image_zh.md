# 回滚

重新部署服务之前的某个部署：包括其镜像 digest **和**配置，该配置同时成为期望配置。卷中的数据不会被恢复。

## 请求

```http
POST /api/service/rollback
Host: run.hola.cloud
```

部署的 `id` 取自服务的 `deployments`（`GET /api/service`）。

```bash
curl -X POST "https://run.hola.cloud/api/service/rollback" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"repository": "project-123/my-app", "deployment_id": "9f2c4e1ab7d34c0e8a51f6b2d9e07c13"}'
```

## 响应

新进入队列的部署，格式与[部署](/zh/docs/run/v1/api-reference/deploy/)相同。它以同样的方式取代当前活动部署：在新部署健康之前，活动部署继续提供服务。

| 状态码 | 说明 |
|------|-------------|
| `200` | 部署已进入队列 |
| `404` | 服务或部署不存在 |
| `409` | 服务已暂停 |
