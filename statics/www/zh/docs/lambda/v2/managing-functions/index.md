<h1>管理 Lambda 函数</h1>

创建 lambda 之后，可以使用 Lambda API 查看它、更新其字段、列出项目的 lambda，或删除它。所有示例都使用项目 API 密钥；带 `X-Project` 的控制台会话同样可用（参见[项目、API 密钥和身份](/zh/docs/platform/identity/)）。

## 函数结构

`javascript` lambda 是一个脚本，每个请求都会从头到尾运行一次。它不导出 handler：它通过全局函数读取请求并写入响应。

```javascript
// POST /api/calc  {"a": 1, "op": "+", "b": 2} -> {"result": 3}
function reply(status, data) {
  setHeader("Content-Type", "application/json; charset=utf-8");
  writeStatus(status);
  write(JSON.stringify(data));
}

var input;
try {
  input = JSON.parse(body() || "{}");
} catch (e) {
  input = null;
}

if (!input || typeof input.a !== "number" || typeof input.b !== "number") {
  reply(400, { error: "a and b must be numbers" });
} else if (input.op === "+") {
  reply(200, { result: input.a + input.b });
} else {
  reply(400, { error: "unsupported operation" });
}
```

所有函数（`body`、`param`、`query`、`auth`、`fetch`、`hola.fetch`、`console`……）见 [JavaScript runtime](../runtime/)。

静态语言（`static-html`、`static-css` 和 `static-js`）在其 method 和 path 上按原样提供 `code`，`Content-Type` 分别为 `text/html`、`text/css` 或 `text/javascript`。

## 更新 Lambda

`PATCH /api/v0/lambdas/{lambda_id}` 只修改你发送的字段：`name`、`language`、`code`、`method`、`path`。

```bash
curl -X PATCH "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"method": "POST", "path": "/api/hello", "code": "write(\"Hello, \" + body());"}'
```

响应是更新后的 lambda。修改立即生效：旧的 method 和 path 不再响应。如果新的 `code` 无法编译，lambda 不会被修改，响应为 `400` 并附带错误，例如：

```json
{"error": {"code": "lambda_compile_error", "message": "the code does not compile: SyntaxError: (anonymous): Line 1:25 Unexpected token ;", "hint": "...", "docs_url": "..."}}
```

## 查看 Lambda 详情

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 列出所有 Lambda

列出项目的 lambda（不含代码）：

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 删除 Lambda

```bash
curl -X DELETE "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应是被删除的 lambda，其路由立即停止响应。

## 权限

项目的任何身份都可以读取和运行其 lambda；创建、更新和删除需要 owner 角色。其他项目的 lambda 返回 `403 forbidden`。所有端点和错误见 [API 参考](../api-reference/)。
