# JavaScript Runtime

`javascript` lambda 是一个**脚本**，而不是模块：不需要导出任何 handler。每个请求到来时，runtime 都会创建一个全新的 JavaScript VM，从头到尾运行脚本，并发送脚本写出的内容。读取请求和写入响应都通过全局函数完成。

```javascript
// GET /api/greet/{name}?lang=es
var name = param("name");
var greeting = query("lang") === "es" ? "Hola" : "Hello";

setHeader("Content-Type", "application/json; charset=utf-8");
write(JSON.stringify({ message: greeting + ", " + name }));
```

## 语言

- 引擎是 [goja](https://github.com/dop251/goja)，一个 ECMAScript 5.1 引擎，并支持 ES2015+ 的大部分特性（`let`/`const`、箭头函数、模板字符串、类、`Map`/`Set`……）。脚本以**严格模式**运行。
- 不支持 `import`、`export` 和 `require`，也不支持 npm 包、Node.js 或浏览器 API：只有标准内置对象（`JSON`、`Math`、`Date`、`RegExp`……）和下面列出的函数。
- 每个请求都使用新的 VM：全局变量不会在请求之间保留。请把状态保存在平台服务中（例如通过 `hola.fetch` 使用 InceptionDB）。
- 一切都是同步的：`fetch` 和 `hola.fetch` 直接返回响应。没有 `setTimeout`，runtime 的任何函数都不返回 `Promise`。

## 请求

| 函数 | 返回值 |
|---|---|
| `method()` | HTTP 方法，例如 `"GET"` |
| `host()` | 客户端调用的 host（`X-Forwarded-Host`，由 Glue 设置） |
| `param(name)` | 路径参数：对路径为 `/items/{id}` 的 lambda 使用 `param("id")`；对 `/files/*` 路径使用 `param("*")` 获取路径的剩余部分。不存在时为 `""` |
| `query(name)` | 查询字符串参数的第一个值，或 `""` |
| `header(name)` | 请求头的第一个值（不区分大小写），或 `""` |
| `headers()` | 所有请求头，值为数组的对象：`{"Content-Type": ["application/json"], ...}` |
| `body()` | 字符串形式的请求体。只能读取**一次**：第二次调用返回 `""`，所以请把它保存在变量中 |
| `auth()` | 由 Glue 验证的调用方，或 `null`（见下文） |
| `requestId()` | 本次调用的请求 id，与 `header("X-Request-Id")` 以及其日志中的值相同 |

```javascript
var input;
try {
  input = JSON.parse(body() || "{}");
} catch (e) {
  input = null;
}
```

## 响应

| 函数 | 作用 |
|---|---|
| `write(...values)` | 将这些值以文本形式追加到响应体。对象请用 `JSON.stringify` 序列化 |
| `writeStatus(code)` | 设置状态码。请在第一次 `write` 之前调用；默认是 `200` |
| `setHeader(name, value)` | 设置响应头，替换之前的值。请在第一次 `write` 之前调用 |
| `addHeader(name, value)` | 为响应头添加一个值，例如第二个 `Set-Cookie` |

如果没有 `Content-Type`，类型会根据写出的前几个字节推断（纯文本为 `text/plain; charset=utf-8`）。返回 JSON 时请显式设置。

```javascript
function reply(status, data) {
  setHeader("Content-Type", "application/json; charset=utf-8");
  writeStatus(status);
  write(JSON.stringify(data));
}
```

## 调用 HTTP 服务：`fetch`

`fetch(url, options)` 发出一个 HTTP 请求，并在响应到达时返回：

```javascript
var r = fetch("https://api.example.com/items", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ name: "first" }),
});
if (r.error || r.statusCode >= 300) {
  console.error("request failed: " + (r.error || r.statusCode + " " + r.body));
}
```

- `options` 是可选的：`method`（默认 `"GET"`）、`headers`（字符串组成的对象）和 `body`（字符串）。
- 它返回 `{status, statusCode, body}`，例如 `{"status": "200 OK", "statusCode": 200, "body": "..."}`，其中 body 为字符串；无法发出请求时返回 `{error}`。它从不抛出异常：请检查 `error`。
- 限制：每个请求 10 秒；响应头最多 4 KiB；响应体最多读取约 1 MiB（超出时 `error` 为 `"response payload too big"`，且响应体被截断）。
- 私有、回环和组播 IP 地址会被拒绝。
- 每个请求都带有 `X-Hola-Recursion`，其值加一。以 3 或更大的值被调用的 lambda 不能再 `fetch`（`error: "recursion limit reached"`），因此相互调用的 lambda 不会无限循环。

## 调用平台：`hola`

| 函数 | 返回值 |
|---|---|
| `hola.url(service)` | 平台服务的 URL：`hola.url("inceptiondb")` 为 `https://inceptiondb.hola.cloud` |
| `hola.token()` | 该 lambda 所属项目的 workload 凭证 `holawl1...` |
| `hola.fetch(service, path, options)` | `fetch(hola.url(service) + path, options)`，并带上 `Authorization: Bearer <hola.token()>` |

```javascript
var r = hola.fetch("inceptiondb", "/v1/databases", { method: "GET" });
write(r.body);
```

项目始终是 lambda 所属的项目，绝不是调用方的项目。没有凭证时（例如在项目功能出现之前创建的 lambda），`hola.token()` 和 `hola.fetch` 会抛出 JavaScript 错误。详情参见 [Workload 身份](/zh/docs/platform/workload-identity/)。

## 配置和 secret：`hola.config` 与 `hola.secret`

每个项目都有配置和 secret，由 Glue 保存。Lambda 在运行时读取它们：

| 函数 | 返回值 |
|---|---|
| `hola.config(name)` | 项目配置项 `name` 的值（字符串），不存在时为 `undefined` |
| `hola.secret(name)` | 项目 secret `name` 的值（字符串），不存在时为 `undefined` |

```javascript
var greeting = hola.config("WELCOME") || "Hello";
var token = hola.secret("ADMIN_TOKEN");
if (token === undefined) {
  writeStatus(503);
  write("ADMIN_TOKEN is not set");
} else if (header("Authorization") !== "Bearer " + token) {
  writeStatus(401);
  write("wrong token");
} else {
  write(greeting + ", admin");
}
```

- 每次调用只读取一次，并按 lambda 缓存 **30 秒**：修改会在 30 秒内到达 lambda，无需重新部署。
- 名称需符合 `^[A-Z_][A-Z0-9_]{0,63}$`。名称无效或 Glue 出错时，会抛出带有 Glue 错误码和消息的 JavaScript 错误（绝不包含值）。
- 绝不要把 secret 写进响应或日志行。作为安全网，通过 `hola.secret()` 读取的值（6 个字符及以上）在 lambda 的控制台输出和项目日志中显示为 `[secret]`；经过你变换的值（例如编码后的）不会被检测到。
- 使用 [hola CLI](/zh/docs/cli/manifest/) 设置它们：`hola.yaml` 中的 `config:`（非机密，在 git 中进行版本管理），以及用于 secret 的 `hola secrets set NAME`（加密、只写：没有任何 API 会返回它们）。Projects API 提供相同的操作：`PUT https://projects.hola.cloud/v0/projects/{project_id}/config/{KEY}` 和 `.../secrets/{NAME}`，请求体为 `{"value": "..."}`。
- 同样的值会以环境变量的形式到达项目的 [Run](/zh/docs/run/) 容器。
- 在本地 runner（`lc run`、`lc start`）中，它们来自环境变量 `HOLA_CONFIG_<NAME>` 和 `HOLA_SECRET_<NAME>`。

## 调用方：`auth()`

`auth()` 返回 Glue 为该请求验证的身份，匿名请求则返回 `null`：

```json
{
  "user": {"id": "user-123", "nick": "ana", "email": "ana@example.com", "picture": "https://..."},
  "kind": "user",
  "subject": "user-123",
  "project": "",
  "route_project": "project-123",
  "roles": [],
  "request_id": "req-5f2c9a7d1e3b4c6a8f0e2d1c"
}
```

- `kind` 为 `user`、`apikey`、`workload` 或 `service`。对于 API 密钥，`user.id` 即 `subject`（`apikey:<id>`），并且有一个 `api_key` 对象（`id`、`name`、`owner_id`）。
- `route_project` 是被调用 host 所属的项目；`project` 和 `roles` 是调用方所操作的项目（如果有）。
- 公开路由任何人都可以调用：如果只允许部分调用方，请在 lambda 中检查 `auth()`。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

签名的身份令牌对 lambda 永远不可见。

## 日志：`console`

`console.log`、`console.info`、`console.warn`、`console.error` 和 `console.debug` 会将其参数发送到[项目日志](/zh/docs/platform/project-logs/)，带有 `source: lambda`、作为 `resource_id` 的 lambda id 以及 `request_id`。未捕获的异常、超时和编译错误也会记录在那里。每条消息在 16 KiB 处截断，每次调用最多发送 200 行 console 输出。

## 其他函数

| 函数 | |
|---|---|
| `uuid()` | 随机 UUID（版本 4），例如 `"0b6f7c1e-..."` |
| `btoa(text)` / `atob(base64)` | 标准 Base64 编码和解码（输入无效时 `atob` 返回 `""`） |
| `sleep(duration)` | 等待一段时间，使用 Go duration 格式，例如 `"200ms"` 或 `"1s"`。每次调用最多 1 秒 |

## 限制和错误

- 一次调用最多运行 **10 秒**，之后会被中断。客户端关闭连接时也会被中断。
- 未捕获的异常或超时会结束脚本：已经写出的内容会被发送，空响应的状态为 `200`。请自行写出需要的错误响应（`writeStatus(500)`），并在项目日志中查看异常。
- 无法编译的脚本在其路由上返回 `500`，响应体为空；编译错误会写入项目日志。`PATCH` 会拒绝无法编译的代码，`POST` 不检查。
