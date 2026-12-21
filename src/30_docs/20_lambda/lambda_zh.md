<h1>Lambda</h1>

HolaCloud Lambda 用于发布在 HolaCloud 内运行的小型 HTTP 处理器。一个 lambda 属于某个项目，并保存其源码和路由（`method` 和 `path`）。项目的 host 通过 `lambda` router 提供它，并通过位于 `lambda.hola.cloud` 的 Lambda API 进行管理。

## 主要功能

### 支持的语言
Lambda 接受这些 `language` 值：`javascript`、`static-html`、`static-css` 和 `static-js`。其他任何值都会保存为 `javascript`。静态语言按原样提供 `code`，其 `Content-Type` 分别为 `text/html`、`text/css` 或 `text/javascript`。

### HTTP 路由
每个 lambda 有一个 `method`（例如 `GET`，或用 `*` 表示任意方法）和一个 `path`（例如 `/api/items/{id}`）。项目某个 host 上的 [`lambda` router](/zh/docs/platform/routing/) 会把请求发送到项目的 lambda，由 method 和 path 与请求匹配的 lambda 进行响应。参见[调用 Lambda 函数](/zh/docs/lambda/v1/invoking-functions/)。

### 公开端点
项目的路由是公开的：任何人都可以调用 `https://<your host>/api/items/42`。Lambda 通过 `auth()`（由 Glue 验证的身份，或 `null`）知道是谁在调用，并自行决定允许什么。

### 管理 API
使用需要认证的 Lambda API（`https://lambda.hola.cloud/api/v0/...`）来创建、查看、更新、删除和测试 lambda。参见 [API 参考](/zh/docs/lambda/v1/api-reference/)。

## 使用场景

- **HTTP API**：构建由 HolaCloud 服务（InceptionDB、Files……）支持的小型请求处理器。
- **Webhooks**：在项目 host 的某个路由上接收第三方事件，例如 `POST /webhooks/github`。
- **静态响应**：使用静态语言提供 HTML、CSS 或客户端 JavaScript。
- **带后端的网站**：在同一个 host 上用 `static` router 提供网站，用 `lambda` router 提供 `/api`。

## Lambda 字段

Lambda 记录使用这些字段：`id`、`created_timestamp`、`owner`、`project_id`、`name`、`language`、`code`、`method` 和 `path`。

## 项目和权限

Lambda 属于创建它的身份所在的项目（`project_id`）。项目的任何身份（成员的会话或项目 API 密钥）都可以读取和运行它；创建、修改和删除 lambda 需要 owner 角色（目前每个成员都是 owner）。在项目功能出现之前创建的 lambda 只对其 `owner` 可用，且需使用用户会话。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

## Runtime

JavaScript lambda 是一个脚本，使用 runtime 提供的函数读取请求并写入响应：

```javascript
var input = JSON.parse(body() || "{}");          // request body
var id = param("id");                             // path parameter {id}
var who = auth();                                 // verified caller, or null
console.log("request " + requestId());            // goes to the project logs
setHeader("Content-Type", "application/json");
writeStatus(201);
write(JSON.stringify({ ok: true, id: id, user: who && who.user && who.user.id }));
```

- `auth()` 返回由 Glue 验证的身份（`user`、`kind`、`subject`、`project`、`roles`、`request_id`……），或 `null`。
- `console.log/info/warn/error/debug`、未捕获的异常、超时和编译错误会以 `source: lambda` 写入[项目日志](/zh/docs/platform/project-logs/)。
- `hola.fetch(service, path, options)` 以 lambda 所属项目的身份调用平台服务（InceptionDB、Files……），无需 API 密钥；`hola.url(service)` 和 `hola.token()` 分别提供 URL 和凭证。参见 [Workload 身份](/zh/docs/platform/workload-identity/)。

完整的函数列表和限制见 [JavaScript runtime](/zh/docs/lambda/v1/runtime/) 参考。

若要将 lambda 与静态网站、数据库和路由一起部署，请使用 [hola CLI](/zh/docs/cli/)。
