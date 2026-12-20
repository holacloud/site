# 运行 Lambda

`/run/{lambda_id}` 按 id 运行 lambda，并按原样返回其响应：lambda 写出的状态、响应头和响应体。它接受任意 HTTP 方法；查询字符串、请求头和请求体会传给 lambda。`param()` 返回 `""`：这里没有路由路径。

它**不是公开的**：lambda 所属项目的任何身份都可以运行它（参见[认证](../)）。要让任何人都能访问某个 lambda，请在项目的 host 上提供它（参见[调用 Lambda 函数](../../invoking-functions/)）。

## 路径参数

| 参数 | 类型 | 说明 |
|-----------|------|-------------|
| `lambda_id` | string | Lambda 标识符 |

## 示例

```bash
curl "https://lambda.hola.cloud/run/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b?name=Ana" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

Lambda 自身的响应，例如：

```text
Hello, Ana
```

静态语言在这里返回空的响应体；它们在项目的 host 上提供。

## 错误

| 状态 | 响应体 | 原因 |
|--------|------|-------|
| 400 | `{"error": "ERROR: lambda <id>: <message>"}` | 代码无法编译 |
| 401 | `{"error": {"code": "unauthenticated", ...}}` | 没有凭证 |
| 403 | `{"error": {"code": "forbidden", ...}}` | Lambda 属于其他项目 |
| 404 | `{"error": "Lambda '<id>' not found"}` | 没有该 id 的 lambda |
