# 修改 Lambda

`PATCH /api/v0/lambdas/{lambda_id}` 修改你发送的字段，其他字段保持不变。新的路由和代码立即生效；旧的 method 或 path 不再响应。

需要 lambda 所属项目的 owner 角色。参见[认证](../)。

## 路径参数

| 参数 | 类型 | 说明 |
|-----------|------|-------------|
| `lambda_id` | string | Lambda 标识符 |

## 请求体

所有字段都是可选的。

| 字段 | 类型 | 说明 |
|-------|------|-------------|
| `name` | string | Lambda 名称 |
| `language` | string | `javascript`（其他任何值）、`static-html`、`static-css` 或 `static-js` |
| `code` | string | JavaScript 源码或静态内容。JavaScript 必须能够编译 |
| `method` | string | 其路由的 HTTP 方法，或用 `*` 表示任意方法 |
| `path` | string | 其路由的 HTTP 路径 |

## 示例

```bash
curl -X PATCH "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"code": "write(\"Hello again\");"}'
```

## 响应

`200`，返回更新后的完整 lambda（与[获取 Lambda](../get-lambda/) 的对象相同）。

## 错误

| 状态 | 响应体 | 原因 |
|--------|------|-------|
| 400 | `{"error": {"code": "lambda_compile_error", "message": "the code does not compile: SyntaxError: ...", ...}}` | `code` 无法编译；不做任何修改 |
| 401 | `{"error": {"code": "unauthenticated", ...}}` | 没有凭证 |
| 403 | `{"error": {"code": "forbidden", ...}}` | Lambda 属于其他项目，或缺少 owner 角色 |
| 404 | `{"error": "Lambda '<id>' not found"}` | 没有该 id 的 lambda |
| 502 | `{"error": "Could not persist the lambda"}` | 无法读取或保存该 lambda |
