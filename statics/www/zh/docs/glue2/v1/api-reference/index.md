# Glue2 API 参考

Glue2 是位于所有 HolaCloud host 之前的网关。除了路由之外，它还在 `https://glue2.hola.cloud` 提供一个小型的自有 API。Projects API（项目、host、router、API 密钥）由 `https://projects.hola.cloud` 提供：参见[管理 API 密钥](/zh/docs/glue2/v1/api-keys/)和[路由和静态网站](/zh/docs/platform/routing/)。

## 认证

公开端点不需要凭证。项目的用量可以使用项目 API 密钥（`Api-Key` 和 `Api-Secret` 标头）或带 `X-Project: <project-id>` 的控制台会话读取。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

`/v0/*` 端点仅限**平台管理员**使用：即在 Glue2 管理员配置中列出的用户的控制台会话。API 密钥永远不是管理员。不带凭证的请求返回 `401`；API 密钥和非管理员用户返回 `403`。

## 公开端点

| 方法 | 路径 | 说明 |
|--------|------|-------------|
| `GET` | `/version` | [Glue2 的版本](/zh/docs/glue2/v1/api-reference/get-version/) |
| `GET` | `/.well-known/hola-identity-keys` | [用于验证 `X-Hola-Identity` 的公钥](/zh/docs/glue2/v1/api-reference/identity-keys/) |
| `GET` | `/openapi.json` | [OpenAPI 规范](/zh/docs/glue2/v1/api-reference/openapi-spec/) |

## 项目端点

| 方法 | 路径 | 说明 |
|--------|------|-------------|
| `GET` | `/v1/usage` | 调用方项目的用量 |

```bash
curl "https://glue2.hola.cloud/v1/usage?from=2026-12-01T00:00:00Z&to=2027-01-01T00:00:00Z&granularity=day" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{
  "project_id": "project-123",
  "from": "2026-12-01T00:00:00Z",
  "to": "2027-01-01T00:00:00Z",
  "granularity": "day",
  "lines": [
    {"project_id": "project-123", "service": "glue", "meter": "requests", "unit": "count", "bucket": "2026-12-01T00:00:00Z", "quantity": 1520}
  ]
}
```

`from` 和 `to` 为 RFC 3339 时间（`from` 默认为当月开始）；`granularity` 为 `hour`、`day`，留空则表示整个区间。

## 平台服务

由平台服务自身使用其服务 API 密钥调用：

| 方法 | 路径 | 说明 |
|--------|------|-------------|
| `POST` | `/v1/usage` | 上报用量记录 |
| `POST` | `/v1/workload-credentials` | 为 lambda 或容器签发 workload 凭证，参见 [Workload 身份](/zh/docs/platform/workload-identity/) |

## 平台管理员

| 方法 | 路径 | 说明 |
|--------|------|-------------|
| `GET` | `/v0/virtualhosts` | [列出网关已知的 host](/zh/docs/glue2/v1/api-reference/list-virtualhosts/) |
| `GET` | `/v0/stats` | [按 host 统计的流量](/zh/docs/glue2/v1/api-reference/traffic-stats/) |
| `GET` | `/v0/status` | [每个项目第一个 host 的状态](/zh/docs/glue2/v1/api-reference/backend-status/) |
| `GET` | `/v0/usage` | 所有项目的用量，或通过 `?project=<project-id>` 指定某个项目 |
