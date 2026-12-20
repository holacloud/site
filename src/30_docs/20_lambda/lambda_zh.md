<h1>Lambda</h1>

HolaCloud Lambda 用于发布在 HolaCloud 内运行的小型 HTTP 处理器。一个 lambda 属于某个项目，并保存其源码和路由元数据。项目的 host 通过 `lambda` router 提供它，也可以通过位于 `lambda.hola.cloud` 的 Lambda API 进行管理。

## 主要功能

### 支持的语言
Lambda 接受这些 `language` 值：`javascript`、`static-html`、`static-css` 和 `static-js`。

### HTTP 路由
每个 lambda 可以保存 `method` 和 `path`。这些字段用于描述 lambda 如何通过 mux router 或你的应用路由层访问。

### 公开和管理调用
使用经过认证的管理端点创建、查看、更新、删除和运行 lambda。当 lambda 需要被 webhook、浏览器或其他外部客户端调用时，使用公开的 run 和 mux 端点。

## 使用场景

- **HTTP API**：构建由 HolaCloud 服务支持的小型请求处理器。
- **Webhooks**：通过公开的 `/run/{lambda_id}` URL 接收第三方事件。
- **静态响应**：使用静态语言模式提供 HTML、CSS 或客户端 JavaScript 片段。
- **Mux 路由**：通过 `/mux/{owner_id}/*` 按所有者路由 path。

## Lambda 字段

Lambda 记录使用这些字段：`id`、`created_timestamp`、`owner`、`project_id`、`name`、`language`、`code`、`method` 和 `path`。

## 项目和权限

Lambda 属于创建它的身份所在的项目（`project_id`）。项目的任何身份（成员的会话或项目 API 密钥）都可以读取和运行它；创建、修改和删除 lambda 需要 owner 角色（目前每个成员都是 owner）。在项目功能出现之前创建的 lambda 只对其 `owner` 可用，且需使用用户会话。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

## Runtime

JavaScript lambda 使用 runtime 提供的函数读取请求并写入响应：

```javascript
var input = JSON.parse(body() || "{}");          // 请求体
var id = param("id");                             // 路径参数 {id}
var who = auth();                                 // 已验证的调用方，或 null
console.log("request " + requestId());            // 写入项目日志
setHeader("Content-Type", "application/json");
writeStatus(201);
write(JSON.stringify({ ok: true, id: id, user: who && who.user && who.user.id }));
```

- `auth()` 返回由 Glue 验证的身份（`user`、`kind`、`subject`、`project`、`roles`、`request_id`……），或 `null`。
- `console.log/info/warn/error/debug`、未捕获的异常、超时和编译错误会以 `source: lambda` 写入[项目日志](/zh/docs/platform/project-logs/)。
- `hola.fetch(service, path, options)` 以 lambda 所属项目的身份调用平台服务（InceptionDB、Files……），无需 API 密钥；`hola.url(service)` 和 `hola.token()` 分别提供 URL 和凭证。参见 [Workload 身份](/zh/docs/platform/workload-identity/)。

若要将 lambda 与静态网站、数据库和路由一起部署，请使用 [hola CLI](/zh/docs/cli/)。
