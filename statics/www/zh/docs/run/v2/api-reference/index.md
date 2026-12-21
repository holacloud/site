# Run API 参考

Run 通过 `https://run.hola.cloud` 提供服务：`/api/*` 下是服务 API（控制台使用的就是它），`/v2/*` 下是 Docker registry。服务由其 repository `<project-id>/<app>` 标识，通过 query string 或 JSON 请求体中的 `repository` 传入。

## 认证

请求经过 Glue。Glue 接受项目 API 密钥（`Api-Key` 和 `Api-Secret` 标头）、带 `X-Project: <project-id>` 的控制台会话或 workload 凭证，并向 Run 转发签名身份。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

```bash
curl "https://run.hola.cloud/api/services" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

- 每次调用都作用于身份所属的项目：列表只显示该项目的服务，请求中出现的每个 `repository` 都必须属于该项目（否则返回 `403`）。
- 项目的任何身份都可以读取（`GET`）；修改需要 owner 角色。
- 不带凭证时 `/api/*` 返回 `401`；没有项目的身份返回 `403 project_required`。
- registry 将同一个 API 密钥用作用户名和密码：`docker login run.hola.cloud -u "$HOLA_API_KEY" -p "$HOLA_API_SECRET"`。

认证错误使用平台格式 `{"error": {"code", "message", "hint"}}`。服务 API 自身的错误为 `{"error": "<消息>"}`：`400` 请求无效，`404` 服务或部署不存在，`409` 冲突（服务已暂停、尚无镜像、镜像正在使用）。

## 服务

| 方法 | 路径 | 说明 |
|--------|------|-------------|
| `GET` | `/api/services` | [列出项目的服务](/zh/docs/run/v1/api-reference/services/) |
| `GET` | `/api/service?repository=` | [获取一个服务](/zh/docs/run/v1/api-reference/services/)：配置、部署和事件 |
| `GET` | `/api/services/summary` | 所有服务的精简状态 |
| `GET` | `/api/service/summary?repository=` | 单个服务的精简状态 |
| `POST` | `/api/service/create` | [不推送镜像直接创建服务](/zh/docs/run/v1/api-reference/services/) |
| `PUT` | `/api/service/config` | [保存期望配置](/zh/docs/run/v1/api-reference/service-config/) |
| `PUT` | `/api/service/secrets?repository=` | [设置 secret](/zh/docs/run/v1/api-reference/service-config/) |
| `DELETE` | `/api/service/secrets?repository=&key=` | [删除一个 secret](/zh/docs/run/v1/api-reference/service-config/) |
| `POST` | `/api/service/deploy` | [部署期望配置](/zh/docs/run/v1/api-reference/deploy/) |
| `POST` | `/api/service/rollback` | [回滚到之前的部署](/zh/docs/run/v1/api-reference/rollback-image/) |
| `POST` | `/api/service/stop` | [暂停服务](/zh/docs/run/v1/api-reference/stop-container/) |
| `POST` | `/api/service/resume` | [重新激活已暂停的服务](/zh/docs/run/v1/api-reference/stop-container/) |

## 镜像和卷

| 方法 | 路径 | 说明 |
|--------|------|-------------|
| `GET` | `/api/service/images?repository=` | repository 的镜像，附带 `usage_bytes` 和 `quota_bytes` |
| `DELETE` | `/api/service/image?repository=&digest=` | 删除一个镜像（及其所有 tag）；若有部署正在使用则返回 `409` |
| `GET` | `/api/service/volume-backups?repository=&volume_id=` | 列出卷的备份 |
| `PUT` | `/api/service/volume-backup-config` | 卷的备份策略：`{"repository", "volume_id", "schedule", "keep"}`，`schedule` 为 `off`、`hourly`、`daily`、`weekly` 或 `monthly` |
| `POST` | `/api/service/volume-backup` | 立即备份卷：`{"repository", "volume_id"}` |
| `POST` | `/api/service/volume-restore` | 恢复备份：`{"repository", "volume_id", "backup_id"}` |

## 实时更新和能力

| 方法 | 路径 | 说明 |
|--------|------|-------------|
| `GET` | `/api/service/stream?repository=` | Server-Sent Events：每次变更时推送完整的服务 |
| `GET` | `/api/services/stream` | Server-Sent Events：每次变更时推送项目各服务的摘要 |
| `GET` | `/api/capabilities` | 节点的功能（卷配额、日志投递、容器安全配置） |

## Registry

| 方法 | 路径 | 说明 |
|--------|------|-------------|
| `GET` | `/v2/` | [Docker Registry v2](/zh/docs/run/v1/api-reference/docker-registry/) 版本检查 |
| `HEAD`, `GET` | `/v2/<repository>/manifests/<reference>` | 检查或下载 manifest |
| `HEAD`, `GET` | `/v2/<repository>/blobs/<digest>` | 检查或下载 blob |
| `POST`, `PATCH`, `PUT` | `/v2/<repository>/blobs/uploads/...` | 上传 blob |
| `PUT` | `/v2/<repository>/manifests/<reference>` | 推送 manifest：完整的 push 会部署服务 |

## 公开端点

| 方法 | 路径 | 说明 |
|--------|------|-------------|
| `GET` | `/version` | [Run 的版本](/zh/docs/run/v1/api-reference/get-version/) |
| `GET` | `/openapi.json` | [OpenAPI 规范](/zh/docs/run/v1/api-reference/openapi/) |

更改服务所属的项目（`/api/service/project`）仅限平台运维人员。
