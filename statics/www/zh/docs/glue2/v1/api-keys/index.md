<h1>管理 API 密钥</h1>

项目 API 密钥是与 HolaCloud 服务进行机器对机器认证的主要方式。每个密钥由一个公共标识符（Api-Key）和一个 secret（Api-Secret）组成。secret 以哈希形式存储，创建后无法检索。每个密钥恰好属于一个项目，并适用于所有平台服务。

## 创建 API 密钥

### 通过控制台

1. 登录 [https://console.hola.cloud](https://console.hola.cloud)。
2. 打开项目并进入 **API keys**。
3. 点击 **Create API Key**。
4. 立即复制 Api-Key 和 Api-Secret——secret 只显示一次。

### 通过 Projects API

API 密钥由位于 `projects.hola.cloud` 的 Projects API 管理，需要使用控制台会话（API 密钥不能管理 API 密钥：`403 ApiKeyNotAllowed`）。scopes 必须恰好指定一个项目，并且该项目归你所有：

```bash
curl -X POST "https://projects.hola.cloud/v0/apikeys" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "CI/CD Key",
    "scopes": [
      {
        "projects": ["project-123"],
        "host_rules": {"*": "{}"}
      }
    ]
  }'
```

预期响应：

```json
{
  "id": "apikey-...",
  "name": "CI/CD Key",
  "key": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "secret": "f0e1d2c3-b4a5-6789-0fed-cba987654321",
  "secret_id": "apisecret-...",
  "secrets": [...],
  "owner_id": "user-1234",
  "scopes": [{"projects": ["project-123"], "host_rules": {"*": "{}"}}],
  "create_timestamp": 1766224800000000000
}
```

| 错误 | 原因 |
|---|---|
| `400 ProjectRequired` | scopes 没有恰好指定一个项目 |
| `403 Forbidden` | 该项目不属于已认证的用户 |

## 使用 API 密钥

向任意平台 host 发送 Api-Key 和 Api-Secret 标头：

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

`hola` CLI 从 `HOLA_API_KEY` 和 `HOLA_API_SECRET` 读取它们，或通过 `hola login` 获取一个由你在浏览器中批准的密钥，名为 `hola CLI · <主机名>`。

## 列出 API 密钥

```bash
curl "https://projects.hola.cloud/v0/apikeys" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

响应是你的密钥列表。列表中永远不会返回 secret——它们只在创建时显示一次。

## 轮换 secret

一个密钥可以拥有多个 secret，因此你可以在不停机的情况下进行轮换：

```bash
# Step 1: Create a new secret for the key
curl -X POST "https://projects.hola.cloud/v0/apikeys/APIKEY_ID/secrets" \
  -H "Cookie: YOUR_SESSION_COOKIE"

# Step 2: Update your applications with the new Api-Secret

# Step 3: Delete the old secret
curl -X DELETE "https://projects.hola.cloud/v0/apikeys/APIKEY_ID/secrets/OLD_SECRET_ID" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

从未使用过的 secret 可以随时删除。已使用过的 secret 只有在更新的 secret 被使用之后才能删除，因此你不会把尚未切换到新 secret 的应用拒之门外。

## 撤销 API 密钥

```bash
curl -X DELETE "https://projects.hola.cloud/v0/apikeys/APIKEY_ID" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

密钥及其所有 secret 都会被删除。之后使用它的任何请求都会收到 `401 Unauthorized`。

## 服务如何验证密钥

后端服务不验证 API 密钥。由 Glue2 在每个请求中验证一次：

1. Glue2 读取 `Api-Key` 和 `Api-Secret` 标头（对于 Run registry，则读取 HTTP Basic 凭证）。
2. 它查找该密钥，并将 secret 与存储的哈希进行比较。
3. 它解析出该密钥所属的项目。
4. 它携带签名的 `X-Hola-Identity`（类型为 `apikey`，项目为该密钥所属项目）转发请求。
5. 如果凭证无效，它返回 `401 Unauthorized`。

服务验证签名身份，并作用于其项目。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

## 安全建议

- **像对待密码一样对待 Api-Secret**：切勿将其写入日志、提交到版本控制系统或通过不安全的渠道分享。
- **每个应用和环境使用一个密钥**：撤销其中一个不会影响其他密钥。
- **定期轮换 secret**：创建新的 secret，将你的应用切换到新 secret，然后删除旧 secret。
- **定期审计密钥**：删除未使用的密钥以减少攻击面。
