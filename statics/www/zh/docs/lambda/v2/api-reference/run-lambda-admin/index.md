# 运行 Lambda 并获取日志

`/api/v0/run/{lambda_id}` 按 id 运行 lambda，并以 JSON 返回其输出和 console 日志。它用于测试（控制台编辑器使用它）。它接受任意 HTTP 方法；查询字符串、请求头和请求体会传给 lambda。`param()` 返回 `""`：这里没有路由路径。

Lambda 所属项目的任何身份都可以运行它。参见[认证](../)。

## 路径参数

| 参数 | 类型 | 说明 |
|-----------|------|-------------|
| `lambda_id` | string | Lambda 标识符 |

## 示例

```bash
curl -X POST "https://lambda.hola.cloud/api/v0/run/0d9e8f7a-6b5c-4d3e-2f1a-0b9c8d7e6f5a" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"a": 1, "op": "+", "b": 2}'
```

## 响应

```json
{
  "body": "{\"result\":3}",
  "elapsed": "2.1ms",
  "logs": [
    {"level": "LOG", "text": "calc 1 + 2 = 3", "timestamp": 1766223000123}
  ]
}
```

| 字段 | 说明 |
|-------|-------------|
| `body` | Lambda 写出的内容，字符串形式 |
| `logs` | 其 `console` 输出行（`level` 为 `LOG`、`INFO`、`WARN`、`ERROR` 或 `DEBUG`；`timestamp` 以毫秒为单位），如有未捕获的异常，也会作为一行 `ERROR` 出现。没有日志时为 `null` |
| `elapsed` | 执行时间 |

Lambda 设置的状态码和响应头（`writeStatus`、`setHeader`）也会应用到此响应上。对于静态语言，响应为 `{"body": "", "logs": [], "elapsed": "..."}`。

## 错误

| 状态 | 响应体 | 原因 |
|--------|------|-------|
| 400 | `{"error": "ERROR: lambda <id>: <message>"}` | 代码无法编译 |
| 401 | `{"error": {"code": "unauthenticated", ...}}` | 没有凭证 |
| 403 | `{"error": {"code": "forbidden", ...}}` | Lambda 属于其他项目 |
| 404 | `{"error": "Lambda '<id>' not found"}` | 没有该 id 的 lambda |
