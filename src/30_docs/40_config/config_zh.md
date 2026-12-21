# 配置

Config 在 `https://config.hola.cloud` 存储两种 JSON 文档：

- **项目配置**（`/v0/configs`）：属于某个项目、由命名条目组成的文档，用于存放应用的设置。每个环境使用一个项目，每个环境读取自己的配置。
- **用户偏好**（`/v1/config`）：每个用户一个自由格式的 JSON 对象，例如用户界面的设置。只有用户会话才能读取或修改它。

## 凭证

| API | 凭证 | 权限 |
|---|---|---|
| `/v0/configs` | 项目 API 密钥、带 `X-Project` 的控制台会话、workload 凭证 | 项目的任何身份都可以读取；创建、修改和删除需要 owner 角色（`403 forbidden`）。没有项目时：`403 project_required`。 |
| `/v1/config` | 仅限控制台会话，带或不带 `X-Project` 均可 | 会话用户的文档，在每个项目中都相同。API 密钥和 workload 凭证会收到 `403 user_required`。 |

```bash
curl "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

## 项目配置

配置有一个自动生成的 `id`、创建它的凭证所在项目的 `project_id`，以及 `entries`：从名称到 `value`（字符串）、`description` 和 `isSecret` 的映射。

```json
{
  "id": "3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c",
  "project_id": "project-123",
  "entries": {
    "database.host": {"description": "Primary database", "value": "db.example.com", "isSecret": false},
    "feature.newCheckout": {"description": "Enable the new checkout", "value": "true", "isSecret": false}
  }
}
```

- `isSecret` 只是随条目一起存储：其值会原样返回给项目的任何身份。
- 配置的条目无法修改：`PATCH` 只接受 `name` 和 `description`，而它们不属于配置的一部分。要修改某个值，请创建一个新配置并删除旧配置。
- 其他项目的配置返回 `404`。

## 用户偏好

`GET /v1/config` 返回会话用户的对象（第一次为 `{}`）；`PATCH /v1/config` 将一个 JSON 对象合并到其中。

```bash
curl "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## API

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

从[入门](/zh/docs/config/v1/getting-started/)开始，或前往 [API 参考](/zh/docs/config/v1/api-reference/)。
