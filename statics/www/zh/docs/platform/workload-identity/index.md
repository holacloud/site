# Workload 身份

在 HolaCloud 上运行的代码无需 API 密钥即可调用平台服务（InceptionDB、Files、InstantLogs……）。平台会为每个 lambda 和每个容器提供一个属于其自身项目的短期 **workload 凭证**，就像云实例从其元数据服务获取凭证一样。

## Workload 凭证

Workload 凭证是一个由 Glue 签名的令牌 `holawl1.<payload>.<signature>`，通过 `Authorization` 标头发送：

```http
Authorization: Bearer holawl1....
```

- 它属于一个项目和一个 workload：`lambda:<lambda id>` 或 `run:<deployment id>`。Glue 会将其转换为该项目中类型为 `workload` 的身份。
- 默认有效期为 15 分钟（可在 1 到 60 分钟之间）。
- 它只能作用于自己的项目：在平台服务上，若 `X-Project` 指定了其他项目，会收到 `403`；在其他项目的 host 上，会收到 `403`。
- 无效或过期的凭证始终返回 `401`。以其他任何方式发送的凭证（未使用 `Bearer` 方案、作为密码、放在 `Api-Key`/`Api-Secret` 中）会被拒绝并返回 `401`，而不会被转发。
- Glue 永远不会将 `Authorization` 标头转发给服务。
- 在你的项目自己的 host 上，只有当项目启用了 API 密钥时才会采用它；否则它会被移除，请求以匿名方式继续。
- 它不能管理项目：Projects API 会以 `403` 拒绝它。

你永远不需要自己创建 workload 凭证：运行你代码的平台服务会向 Glue 申请（`POST https://glue2.hola.cloud/v1/workload-credentials`，仅限平台服务使用）并将其交给你的代码。

## 在 lambda 中：`hola`

Lambda runtime 提供一个 `hola` 对象：

| 函数 | 返回值 |
|---|---|
| `hola.url(service)` | 平台服务的 URL，例如对 `"inceptiondb"` 返回 `https://inceptiondb.hola.cloud`。`service` 必须是小写的 DNS 标签。 |
| `hola.token()` | 该 lambda 所属项目的 workload 凭证 `holawl1...`。 |
| `hola.fetch(service, path, options)` | `fetch(hola.url(service) + path, options)`，并添加 `Authorization: Bearer <hola.token()>`。 |

```javascript
// 列出该 lambda 所属项目的数据库
var r = hola.fetch("inceptiondb", "/v1/databases", { method: "GET" });
if (r.error || r.statusCode >= 300) {
  console.error("list failed: " + (r.error || r.body));
}
write(r.body);

// 同样的操作，手动实现
var r2 = fetch(hola.url("inceptiondb") + "/v1/databases", {
  headers: { Authorization: "Bearer " + hola.token() },
});
```

- 项目始终是该 lambda 所属的项目，绝不会取自调用方（标头、身份或域名）。
- `hola.token()` 会缓存凭证并在其过期前续期，因此在每个请求中调用它的开销很小。
- `hola.fetch` 会替换 `options.headers` 中的任何 `Authorization`，`path` 必须以 `/` 开头，并且凭证只会发送到该平台 host：重定向到其他域名时不会携带它。它的返回值与 `fetch` 相同（`status`、`statusCode`、`body`、`error`），限制也相同。
- 没有凭证时它们会抛出 JavaScript 错误：例如 `hola.token: workload credentials not configured`，或者对于在项目功能出现之前创建的 lambda（它没有项目）。
- 凭证是项目的机密：不要将其写入响应或日志。
- 在本地运行器（`lc run`、`lc start`）中，`hola.url` 可以使用，而 `hola.token` 和 `hola.fetch` 会抛出错误（没有项目）。

使用 [hola CLI](/zh/docs/cli/manifest/) 时，lambda 代码还会在部署时收到项目资源的 id（`${db.main}`、`${bucket.uploads}`），因此 lambda 完全不需要任何配置：

```javascript
var DB = "${db.main}";
var r = hola.fetch("inceptiondb", "/v1/databases/" + DB + "/collections/items:insert", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ id: uuid(), name: "first" }),
});
```

## 在容器中：`HOLA_TOKEN_URL`

每个 Run 容器除了自身的环境变量和 secret 之外，还会收到以下变量：

| 变量 | 值 |
|---|---|
| `HOLA_PROJECT_ID` | 拥有该服务的项目 |
| `HOLA_DEPLOYMENT_ID` | deployment id（其日志中的 `resource_id`） |
| `HOLA_SERVICE` | 服务的 repository，`<project-id>/<app>` |
| `HOLA_DOMAIN` | 平台域名，`hola.cloud` |
| `HOLA_API_URL` | 平台基础 URL，`https://hola.cloud` |
| `PORT` | 内部端口，除非你自己定义了 `PORT` |
| `HOLA_TOKEN_URL` | 提供 workload 凭证的元数据端点 |
| `HOLA_METADATA_SECRET` | 容器用于 `HOLA_TOKEN_URL` 的 secret |

这些变量的优先级始终高于你自己定义的同名变量或 secret，因此容器可以信任它们。`HOLA_TOKEN` 是保留名称，永远不会被设置：放在变量中的令牌会在容器运行期间过期。

向 `HOLA_TOKEN_URL` 请求凭证，在 `X-Hola-Metadata-Secret` 标头中发送 secret（切勿放在查询字符串中），然后将其用作 bearer 令牌：

```sh
TOKEN=$(curl -s -H "X-Hola-Metadata-Secret: $HOLA_METADATA_SECRET" "$HOLA_TOKEN_URL" | jq -r .token)
curl -H "Authorization: Bearer $TOKEN" https://inceptiondb.hola.cloud/v1/databases
```

响应为：

```json
{"token": "holawl1...", "expires_at": 1766224800, "project_id": "project-123", "workload": "run:<deployment id>"}
```

返回的令牌始终至少还有两分钟的有效期。当剩余时间不足一分钟，或某次调用收到 `401` 时，请重新请求：这样做开销很小，Run 会缓存它。

该端点只响应它所分配给的容器，并且仅在其 deployment 存活期间：

| 状态 | 代码 | 原因 |
|---|---|---|
| 401 | `missing_secret` | 缺少 `X-Hola-Metadata-Secret` 标头 |
| 401 | `invalid_secret` | secret 错误，或该 deployment 已不再运行 |
| 403 | `forbidden_source` | 请求并非来自容器自身的地址 |
| 502 | `mint_failed` | Glue 未签发凭证 |

只有当 Run 安装启用了元数据端点且服务属于某个项目时，才会设置 `HOLA_TOKEN_URL` 和 `HOLA_METADATA_SECRET`。
