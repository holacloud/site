<h1>认证</h1>

Glue2 在请求到达任何服务之前，对每个请求只认证一次。它支持三种凭证：**项目 API 密钥**、**会话**和 **workload 凭证**。认证结果是一个由服务验证的签名身份；服务永远看不到凭证本身。

## 项目 API 密钥

API 密钥提供机器对机器的认证。每个密钥由两部分组成：**Api-Key**（公共标识符）和 **Api-Secret**（私有密钥）。secret 以哈希形式存储，创建后无法检索。

每个 API 密钥恰好属于一个项目，并且只能作用于该项目。同一个密钥适用于所有平台服务：

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Run registry 接受将同一个密钥作为 HTTP Basic 凭证（`docker login run.hola.cloud -u <api key> -p <api secret>`）。

在 Projects API 上，API 密钥只能读取自己的项目并替换其 router；其他所有操作都需要会话（`403 ApiKeyNotAllowed`）。

## 会话

基于会话的认证供 HolaCloud 控制台的浏览器用户使用。用户通过 `auth.hola.cloud` 使用 Google 或 GitHub 登录，会话保存在适用于 HolaCloud 子域名的 HTTP-only、Secure Cookie 中。

一个用户可以是多个项目的 owner，因此使用会话发出的请求通过 `X-Project: <project-id>` 标头选择项目。Glue2 会检查用户是否为该项目的成员；带有多个 `X-Project` 标头的请求会被拒绝，返回 `400`。没有 `X-Project` 时请求没有项目，需要项目的服务会返回 `403 project_required`。

## Workload 凭证

在 HolaCloud 上运行的代码（lambda 和 Run 容器）会获得属于其自身项目的短期凭证，并将其作为 bearer 令牌发送：

```http
Authorization: Bearer holawl1....
```

它们默认有效期为 15 分钟，只能作用于自己的项目，并且永远不会被转发到后端。无效或过期的凭证会收到 `401`，以其他任何方式发送的凭证（未使用 `Bearer` 方案、作为密码、放在 `Api-Key`/`Api-Secret` 中）会被拒绝并返回 `401`。参见 [Workload 身份](/zh/docs/platform/workload-identity/)。

## 可选认证与必需认证

Glue2 解析凭证并转发请求；由各服务决定哪些内容需要认证：

- 匿名请求会不带身份地通过。在需要身份的端点上，服务会返回 `401 unauthenticated`。
- 带有无效凭证的请求会被拒绝，返回 `401`。
- 在项目的 host 上，只有当项目启用了 API 密钥时，才会采用 API 密钥和 workload 凭证。

## 签名身份

认证之后，Glue2 会移除客户端发送的身份标头，并添加 `X-Hola-Identity`：一个使用 Ed25519 签名的令牌，有效期 60 秒，且仅对请求所指向的 host 有效，包含项目、调用方类型（`user`、`apikey`、`workload`、`service`）、用户和请求 ID。服务使用 Glue2 的公钥验证它，不信任其他任何内容。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

所有服务的错误都使用相同的 JSON 结构：

```json
{"error": {"code": "unauthenticated", "message": "...", "hint": "...", "docs_url": "..."}}
```

## 认证流程摘要

```
Method        Credentials                    Typical Use            Scope
──────────────────────────────────────────────────────────────────────────────
API Key       Api-Key + Api-Secret           Scripts, CI, hola CLI  One project
Session       Cookie (http-only) + X-Project Browser users          The user's projects
Workload      Authorization: Bearer holawl1  Lambdas, containers    Their own project
```

## 通过控制台管理 API 密钥

API 密钥在 HolaCloud 控制台的 **project > API keys** 中管理。在那里你可以：

- 创建新的密钥对（Api-Key + Api-Secret）
- 查看现有密钥（secret 只在创建时显示一次）
- 撤销密钥

## 安全最佳实践

- **每个环境一个项目**：staging 和 production 是使用不同密钥的独立项目，因此 staging 密钥永远无法触及 production。
- **定期轮换密钥**：定期生成新的 secret 并更新你的应用。
- **优先使用 workload 凭证**：在 HolaCloud 上运行的代码应使用 `hola.fetch` 或 `HOLA_TOKEN_URL`，而不是 API 密钥。
- **仅使用 HTTPS**：始终使用 `https://`——切勿通过明文 HTTP 发送凭证。
- **安全地存储 secret**：使用环境变量或密钥管理器。切勿在源代码中硬编码 secret。
- **立即撤销泄露的密钥**：如果密钥被泄露，请使用控制台或 API 撤销它们。

## 后续步骤

- 在[管理 API 密钥](/zh/docs/glue2/v1/api-keys/)中了解如何创建和管理 API 密钥。
- 在[架构与路由](/zh/docs/glue2/v1/architecture-routing/)中查看架构和路由。
