<h1>调用 Lambda 函数</h1>

Lambda 在其项目的 host 上按 method 和 path 调用。Lambda API 还提供按 id 测试 lambda 的端点。

## 在项目的 host 上

[`lambda` router](/zh/docs/platform/routing/) 会把某个 host（或其某些路径前缀）的请求发送到项目的 lambda。Glue 不会重写路径，因此 lambda 的路径必须包含 router 前缀：router 位于 `/api` 时，路径为 `/api/items/{id}` 的 lambda 响应 `https://app.example.com/api/items/42`。

```bash
curl -X POST "https://app.example.com/api/calc" \
  -H "Content-Type: application/json" \
  -d '{"a": 1, "op": "+", "b": 2}'
```

这些路由是**公开的**：不需要凭证。当调用方带有会话或凭证时，`auth()` 返回其已验证的身份（否则为 `null`），由 lambda 决定允许什么。参见 [JavaScript runtime](../runtime/)。

### 路由如何匹配

| Lambda 路径 | 匹配 | 不匹配 |
|---|---|---|
| `/api/hello` | `/api/hello` | `/api/hello/`, `/api/Hello`, `/api` |
| `/api/items/{id}` | `/api/items/42` (`param("id")` is `"42"`) | `/api/items`, `/api/items/42/x` |
| `/files/*` | `/files/a/b.txt` (`param("*")` is `"a/b.txt"`) | `/files` |

- 路径按段逐一匹配，并区分大小写。末尾的 `/` 构成不同的路径。
- `{name}` 恰好匹配一个段；末尾的 `*` 匹配路径的剩余部分。
- `method` 必须是完全一致的大写方法（`GET`、`POST`……），或用 `*` 表示任意方法。
- 查询字符串不属于路径：用 `query(name)` 读取。
- 如果项目中有两个 lambda 的 method 和 path 相同，由最新的那个响应。
- 没有 `method` 或 `path` 的 lambda 不会被提供。
- 没有 lambda 提供该路径时，返回 `404` `lambda_not_found`；路径存在但方法不同时，返回 `405` `method_not_allowed` 和 `Allow` 响应头。`HEAD` 请求由 `GET` 的 lambda 处理。
- 在写出响应之前失败的 lambda 返回 `500` `lambda_error` 或 `504` `lambda_timeout`；代码无法编译的 lambda 返回 `500` `lambda_compile_error`。

这些错误是 JSON，带有 `request_id`，可用来在项目日志中查找详情：

```json
{"error": {"code": "lambda_not_found", "message": "no lambda of this project serves GET /api/helo", "hint": "...", "docs_url": "...", "request_id": "req-..."}}
```

### Webhooks

让第三方服务指向你 host 上的某个路由，例如对 method 为 `POST`、path 为 `/webhooks/github` 的 lambda 使用 `https://app.example.com/webhooks/github`。由于该路由是公开的，请在 lambda 内部验证请求（例如检查请求头中的共享密钥）。

## 按 id 测试 Lambda

Lambda API 可以按 id 运行 lambda。这些端点需要 lambda 所属项目的凭证（API 密钥，或带 `X-Project` 的会话），并接受任意方法；查询字符串、请求头和请求体会传给 lambda。这里路径参数为空：`param()` 返回 `""`。

`/api/v0/run/{lambda_id}` 以 JSON 返回输出和 console 日志：

```bash
curl -X POST "https://lambda.hola.cloud/api/v0/run/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"a": 1, "op": "+", "b": 2}'
```

```json
{"body": "{\"result\":3}", "elapsed": "2.1ms", "logs": [{"level": "LOG", "text": "calc 1 + 2 = 3", "timestamp": 1766223000123}]}
```

`/run/{lambda_id}` 按原样返回 lambda 的响应（状态、响应头和响应体）：

```bash
curl -X POST "https://lambda.hola.cloud/run/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"a": 1, "op": "+", "b": 2}'
```

## Mux 预览

`lambda.hola.cloud` 上的 `/mux/{project_id}/{path}` 在 Lambda API host 上提供项目的路由，方式与项目的 host 相同。控制台编辑器用它来预览 lambda。它需要用户会话，并且只提供调用用户自己创建的 lambda（其他路由返回 `403 forbidden`）：要调用项目的 lambda，请使用项目的 host。

## 正在运行的调用

`GET /ongoing` 列出项目中此刻正在运行的 lambda 调用（参见[列出正在进行的调用](../api-reference/ongoing/)）。

## 限制

一次调用最多运行 10 秒，并使用新的 JavaScript VM。`fetch` 最多等待 10 秒，最多读取约 1 MiB。详情参见 [JavaScript runtime](../runtime/)。
