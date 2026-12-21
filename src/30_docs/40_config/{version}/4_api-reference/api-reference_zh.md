# Config API 参考

基础 URL：`https://config.hola.cloud`

## 认证

凭证发送给 Glue，Glue 将签名身份转发给 Config。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

| API | 凭证 | 权限 |
|---|---|---|
| `/v0/configs` | 项目 API 密钥、带 `X-Project` 的控制台会话、workload 凭证 | 项目的任何身份都可以读取；创建、修改和删除需要 owner 角色（`403 forbidden`）。没有项目时：`403 project_required`。 |
| `/v1/config` | 仅限控制台会话，带或不带 `X-Project` 均可 | 会话用户的文档，在每个项目中都相同。API 密钥和 workload 凭证会收到 `403 user_required`。 |

```bash
curl "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 端点

| 方法 | 路径 | 描述 |
|--------|------|-------------|
| GET | `/v0/configs` | [列出项目的配置](/zh/docs/config/v1/api-reference/list-configs/) |
| POST | `/v0/configs` | [创建配置](/zh/docs/config/v1/api-reference/create-config/) |
| GET | `/v0/configs/{config_id}` | [获取配置](/zh/docs/config/v1/api-reference/get-config/) |
| PATCH | `/v0/configs/{config_id}` | [修补配置](/zh/docs/config/v1/api-reference/patch-config/)：不会修改 `entries` |
| DELETE | `/v0/configs/{config_id}` | [删除配置](/zh/docs/config/v1/api-reference/delete-config/) |
| GET | `/v1/config` | [获取用户的偏好设置](/zh/docs/config/v1/api-reference/get-user-config/) |
| PATCH | `/v1/config` | [合并到用户的偏好设置](/zh/docs/config/v1/api-reference/update-user-config/) |
| GET | `/openapi.json` | [OpenAPI 规范](/zh/docs/config/v1/api-reference/openapi/)，无需凭证 |
| GET | `/version` | [服务版本](/zh/docs/config/v1/api-reference/version/)，无需凭证 |

## 错误

认证和权限错误使用平台的格式：

```json
{"error": {"code": "user_required", "message": "this endpoint stores the preferences of a user", "hint": "call it with a user session; project configs are under /v0/configs"}}
```

不存在的配置返回 `404`，内容为 `{"error": {"name": "NotFound", "message": "Config not found"}}`。

| 状态码 | 错误 | 原因 |
|---|---|---|
| 400 | | JSON 请求体格式错误 |
| 401 | `unauthenticated` | 没有凭证，或凭证无效 |
| 403 | `project_required` | `/v0`：凭证没有项目 |
| 403 | `forbidden` | `/v0`：不是项目的 owner（写操作） |
| 403 | `user_required` | `/v1`：凭证不是用户会话 |
| 404 | `NotFound` | 配置不存在或属于其他项目 |
| 500 | | 请求体与类型不匹配，例如 `value` 不是字符串，或请求体为空 |
