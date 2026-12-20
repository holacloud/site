<h1>架构与路由</h1>

Glue2 是位于所有 HolaCloud 服务前面的中央反向代理。所有传入流量——无论是来自浏览器用户、API 客户端还是内部服务——在到达目的地之前都经过 Glue2。

## 反向代理

Glue2 作为第 7 层反向代理运行。它终止 TLS 连接，检查每个请求，验证调用方身份，然后将请求转发到相应的后端服务。没有外部流量直接到达 HolaCloud 服务；Glue2 是唯一的入口点。

```
Client ──▶ Glue2 (auth check) ──▶ Backend Service
              │
              ├──▶ InceptionDB
              ├──▶ Lambda
              ├──▶ Files
              ├──▶ Config
              ├──▶ KVNode
              ├──▶ Scheduler
              └──▶ Logs
```

## 基于虚拟主机的路由

Glue2 根据 `Host` 标头路由请求。平台服务使用保留的 host：

| Host | 服务 |
|------|---------|
| `console.hola.cloud` | HolaCloud 控制台 |
| `projects.hola.cloud` | Projects API（项目、API 密钥、host、router） |
| `inceptiondb.hola.cloud` | InceptionDB |
| `lambda.hola.cloud` | Lambda 管理 API |
| `files.hola.cloud` | Files |
| `instantlogs.hola.cloud` | InstantLogs |
| `run.hola.cloud` | Run registry 和控制台 |

其他所有 host 都属于某个项目：项目创建时获得的子域名，或为其验证过的自定义域名。每个项目 host 由该项目的 router（`lambda`、`static`、`container` 或 `proxy`）提供服务，router 可以按路径前缀拆分一个 host。参见[路由和静态网站](/zh/docs/platform/routing/)。

## 代理流程

1. 客户端向平台 host 或某个项目的 host 发送 HTTP 请求。
2. Glue2 终止 TLS 连接并读取 `Host` 标头。
3. Glue2 对调用方进行身份验证（会话 Cookie、项目 API 密钥或 workload 凭证），并解析出请求所作用的项目。无效的凭证会被拒绝，返回 `401`。
4. 对于项目 host，Glue2 按最长匹配路径前缀选择 router。
5. Glue2 移除客户端发送的身份标头，并添加其签名身份。
6. 请求被转发到后端服务。
7. 后端响应以流的方式返回给客户端，Glue2 写入项目的访问日志。

## 转发的标头

转发到后端时，Glue2 会设置：

| 标头 | 描述 |
|--------|-------------|
| `X-Hola-Identity` | 使用 Ed25519 签名的调用方身份：项目、类型（`user`、`apikey`、`workload`、`service`）、用户、角色和请求 ID。有效期 60 秒，且仅对所指向的 host 有效 |
| `X-Request-Id` | 请求 ID，也会出现在身份和访问日志中 |
| `X-Holacloud-Project-Id` | 拥有该路由的项目（Glue2 始终会设置它；客户端发送的值会被移除） |
| `X-Holacloud-Service` | 对于 `container` router，处理该请求的 Run 服务 |
| `X-Forwarded-For` | 原始客户端 IP 地址 |
| `X-Forwarded-Proto` | 原始协议（`http` 或 `https`） |

服务使用 Glue2 的公钥（`https://glue2.hola.cloud/.well-known/hola-identity-keys`）验证 `X-Hola-Identity`，不信任任何其他身份标头。Workload 凭证的 `Authorization` 标头永远不会被转发。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

## V0 管理端点

Glue2 在 `/v0/` 下公开了一组管理端点：

### 列出虚拟主机

```bash
curl "https://api.hola.cloud/v0/virtualhosts" \
```

```json
["my-project.hola.cloud", "api.my-project.hola.cloud"]
```

### 流量统计

```bash
curl "https://api.hola.cloud/v0/stats" \
```

### 后端健康状态

```bash
curl "https://api.hola.cloud/v0/status" \
```

```json
[
  {
    "id": "project-123",
    "name": "My Project",
    "host": "my-project.hola.cloud",
    "status": 200,
    "statusText": "200 OK"
  }
]
```

## 后续步骤

- 在[身份验证](/zh/docs/glue2/v1/authentication/)中了解身份验证机制。
- 在[管理 API 密钥](/zh/docs/glue2/v1/api-keys/)中了解如何管理 API 密钥。
