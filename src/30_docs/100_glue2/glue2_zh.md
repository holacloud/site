# Glue2

Glue2 是 HolaCloud 的中央 API 网关。它对每个传入请求只认证一次，解析出请求所作用的项目，将其路由到正确的后端，并写入项目的访问日志。所有发往 HolaCloud 服务以及你的项目 host 的流量都经过 Glue2。

## 身份验证

Glue2 接受三种凭证：

### 会话
控制台用户的浏览器会话（使用 Google 或 GitHub 登录）。请求通过 `X-Project: <project-id>` 标头选择项目；Glue2 会检查用户是否为该项目的成员。

### 项目 API 密钥
使用密钥和 secret 对进行的机器间访问，通过 `Api-Key` 和 `Api-Secret` 标头发送。每个密钥属于一个项目，并适用于所有服务。

### Workload 凭证
短期有效的 `holawl1...` 令牌，以 `Authorization: Bearer` 方式发送，lambda 和容器使用它以自身项目的身份调用平台。参见 [Workload 身份](/zh/docs/platform/workload-identity/)。

## 签名身份

服务永远看不到你的凭证。Glue2 转发每个已认证的请求时都会附带 `X-Hola-Identity`，这是一个短期有效、使用 Ed25519 签名的令牌，包含项目、调用方类型（`user`、`apikey`、`workload`、`service`）以及请求 ID。服务只信任该标头：客户端发送的身份标头（`X-Glue-Authentication`、`X-Holacloud-*`）不会被信任。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

## 路由

Glue2 先根据 `Host` 标头、再根据路径来路由请求。平台服务有各自的 host（`inceptiondb.hola.cloud`、`files.hola.cloud`……）。每个项目的 host 由该项目的 **router** 提供服务：

| Router | 服务内容 |
|---|---|
| `lambda` | 项目的 lambda |
| `static` | 来自项目某个 bucket 的静态网站 |
| `container` | 项目的某个 Run 服务 |
| `proxy` | 另一个 HTTP 服务器 |

多个 router 可以通过服务不同的路径前缀（`/`、`/api`、`/svc`）来共享一个 host；最长匹配前缀优先。参见[路由和静态网站](/zh/docs/platform/routing/)。

```
┌─────────────┐     ┌──────────┐     ┌──────────────────────────┐
│   Client    │────▶│  Glue2   │────▶│ lambda / static /        │
└─────────────┘     └──────────┘     │ container / proxy router │
                           │         └──────────────────────────┘
                           ├────▶ InceptionDB
                           ├────▶ Lambda
                           ├────▶ Files
                           └────▶ InstantLogs / Run / etc.
```

## 访问日志

每个发往项目 host 的请求，以及项目使用其凭证对平台服务发起的每次调用，都会被记录，包括 host、method、路径、状态、大小、耗时、客户端地址、user agent 和请求 ID。日志写入 `source: glue` 的[项目 logger](/zh/docs/platform/project-logs/)，与处理该请求的 lambda 和容器的日志放在一起。
