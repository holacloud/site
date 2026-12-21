# 服务配置

保存配置会更改服务的**期望**配置：正在运行的部署保持自己的配置，直到你[部署](/zh/docs/run/v1/api-reference/deploy/)或推送新镜像。

## 保存配置

```http
PUT /api/service/config
Host: run.hola.cloud
```

请求体包含 `repository` 和完整的 `config`。省略的字段会取默认值，而不是当前值：先读取服务（`GET /api/service`），修改 `desired_config` 后再整体发送回去。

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

| 字段 | 默认值 | 说明 |
|-------|---------|-------------|
| `internal_port` | `8080` | 容器监听的端口（`PORT` 会设为该值） |
| `cpus` | `0.5` | CPU 限制 |
| `memory_bytes` | `536870912` | 内存限制（至少 6 MiB） |
| `image_quota_bytes` | `0` | repository 的镜像存储配额（`0`：不限制） |
| `env` | `{}` | 环境变量 |
| `files` | `[]` | 配置文件，以只读方式挂载：`path`、`content`（最大 4 MiB） |
| `volumes` | `[]` | 卷：`name`、`path`、`size_bytes`、`read_only` |
| `startup_timeout_seconds` | `60` | 新部署接受 TCP 连接的最长等待时间（1 到 3600） |
| `stability_seconds` | `3` | 取代上一个部署前必须保持健康的时间（0 到 300） |
| `drain_seconds` | `30` | 留给上一个部署处理完请求的时间（0 到 300） |

文件和卷由服务器分配 `id`；回传时请保留，新增的则省略。未知字段会以 `400` 拒绝。响应为更新后的服务。

## Secret

secret 是值永远不会被返回的环境变量（服务只在 `secret_env` 中显示其名称）。它们在创建容器时注入，因此会随下一次部署进入运行中的服务。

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

secret 不能与 `env` 中的变量同名（`409`）。两个调用都返回服务。
