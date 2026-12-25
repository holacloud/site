# 项目、API 密钥和身份

Glue 对每个请求只认证一次（使用会话、项目 API 密钥或 workload 凭证），并解析出该请求所作用的**项目**。服务以签名身份的形式接收该结果，永远看不到你的凭证。

```
client ──(cookie | Api-Key/Api-Secret | Bearer holawl1...)──▶ Glue ──(X-Hola-Identity)──▶ service
```

## 项目 API 密钥

项目 API 密钥是一对值：公开的 `Api-Key` 和私密的 `Api-Secret`。它恰好属于一个项目，并且只能作用于该项目。

在控制台中创建（**project > API keys**）。secret 只显示一次：请将其保存在密钥管理器或环境变量中，切勿写入代码。

向任意平台 host 发送这两个标头即可。同一个密钥适用于所有服务：

```bash
curl "https://inceptiondb.hola.cloud/v1/databases" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Run 的 Docker registry 将同一个密钥用作用户名和密码：

```bash
docker login run.hola.cloud -u "$HOLA_API_KEY" -p "$HOLA_API_SECRET"
```

也可以使用控制台会话通过 Projects API 管理 API 密钥。密钥的 scopes 中必须恰好指定一个项目（否则返回 `400 ProjectRequired`）：

```bash
curl -X POST "https://projects.hola.cloud/v0/apikeys" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"name": "ci", "scopes": [{"projects": ["project-123"], "host_rules": {"*": "{}"}}]}'
```

响应中包含 `key` 和 `secret`。关于列出、轮换和删除密钥，请参阅[管理 API 密钥](/zh/docs/glue2/v1/api-keys/)。

API 密钥可以在 Projects API 中读取项目并替换其 router（参见[路由](/zh/docs/platform/routing/)）。其余所有操作（创建或删除项目、owner、API 密钥、host 验证）都需要会话：API 密钥会收到 `403 ApiKeyNotAllowed`。

## 会话

用户通过浏览器会话使用控制台（使用 Google 或 GitHub 登录）。会话属于某个用户，而该用户可能是多个项目的 owner，因此使用会话发出的请求通过 `X-Project: <project-id>` 标头选择项目。Glue 在使用该项目之前会检查用户是否为该项目的成员；带有多个 `X-Project` 标头的请求会被拒绝，返回 `400`。

## Workload 凭证

在 HolaCloud 上运行的代码（lambda 和容器）不需要 API 密钥：平台会为其提供一个属于其自身项目的短期凭证。参见 [Workload 身份](/zh/docs/platform/workload-identity/)。

## 签名身份

Glue 转发每个已认证的请求时都会附带 `X-Hola-Identity` 标头：这是由 Glue 使用 Ed25519 签名的令牌（`hola1.<payload>.<signature>`）。它包含：

- 请求所作用的**项目**（它创建或读取的每个资源的所有者）；
- 调用方的**类型**：`user`、`apikey`、`workload` 或 `service`；
- 调用背后的用户（会话的用户，或 API 密钥的创建者）及其角色；
- **请求 ID**，也会出现在 `X-Request-Id` 标头中，用于关联日志。

令牌有效期为 60 秒，并针对请求所指向的 host 签名，因此一个服务收到的令牌无法被重放到另一个服务。Glue 的公钥发布在 `https://glue2.hola.cloud/.well-known/hola-identity-keys`。

服务只信任此标头。客户端发送的身份标头（例如 `X-Glue-Authentication`、`X-Holacloud-Project-Id` 或 `X-Holacloud-Tenant-Project-Id`）不会被信任，而 `X-Project` 只由 Glue 读取。

你自己的代码同样会收到已验证的身份：

- 在 lambda 中，`auth()` 返回调用方（`user.{id,nick,email,picture}`、`kind`、`subject`、`project`、`route_project`、`roles`、`request_id`、`api_key`），匿名请求则返回 `null`。签名令牌本身对 lambda 不可见。
- 容器会收到 Glue 发送的原样 `X-Hola-Identity` 标头。参见[如何验证](/zh/docs/platform/verify-identity/)。

## 资源归属

| 服务 | 属于项目的内容 |
|---|---|
| InceptionDB | 数据库 |
| Lambda | Lambda |
| Files | Bucket（文件属于其 bucket 所在的项目） |
| InstantLogs | Logger，包括[项目 logger](/zh/docs/platform/project-logs/) |
| Run | 容器服务：registry 中的 repository `<project-id>/<app>` |
| Config | `v0` 配置（`v1` 保存每个用户的偏好设置） |
| Scheduler | Scheduler：每个项目都有自己的命名空间 |
| Queues | 队列：每个项目都有自己的命名空间，因此两个项目可以各自拥有一个 `jobs` 队列 |
| KVNode | Collection：每个项目都有自己的命名空间 |

各处规则相同：

- 项目的任何身份（成员的会话或项目 API 密钥）都可以读取项目的资源。创建、修改和删除资源需要 **owner** 角色；目前每个成员和每个项目 API 密钥都是 owner。
- 其他项目的资源返回 `404`（或 `403`），绝不返回其内容。
- 没有项目的调用会收到 `403 project_required`。

### 项目出现之前创建的资源

在项目功能出现之前创建的资源没有项目。拥有这些资源的用户仍可通过会话（不带 `X-Project`）访问它们，但 API 密钥永远无法访问。在没有项目的情况下创建资源已被弃用，并且只允许用户会话这样做。
