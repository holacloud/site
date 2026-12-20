# 创建 Lambda

`POST /api/v0/lambdas` 在调用方的项目中创建一个 lambda。其路由会立即在项目的 host 上提供。

需要项目的 owner 角色（项目 API 密钥拥有该角色）。参见[认证](../)。

## 请求体

| 字段 | 类型 | 说明 |
|-------|------|-------------|
| `name` | string | Lambda 名称 |
| `language` | string | `javascript`（默认：其他任何值）、`static-html`、`static-css` 或 `static-js` |
| `code` | string | JavaScript 源码或静态内容 |
| `method` | string | 其路由的 HTTP 方法（`GET`、`POST`……），或用 `*` 表示任意方法 |
| `path` | string | 其路由的 HTTP 路径，例如 `/api/items/{id}` |

没有必填字段，但没有 `method` 或 `path` 的 lambda 不会在项目的 host 上提供。这里不检查代码：无法编译的 `javascript` lambda 会在其路由上返回 `500`（`PATCH` 会检查）。

## 示例

```bash
curl -X POST "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "hello",
    "language": "javascript",
    "method": "GET",
    "path": "/api/hello",
    "code": "write(\"Hello, \" + (query(\"name\") || \"world\"));"
  }'
```

## 响应

`200`，返回新的 lambda：

```json
{
  "id": "6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b",
  "created_timestamp": 1766223000123456789,
  "owner": "user-123",
  "project_id": "project-123",
  "name": "hello",
  "language": "javascript",
  "code": "write(\"Hello, \" + (query(\"name\") || \"world\"));",
  "method": "GET",
  "path": "/api/hello"
}
```

## 错误

| 状态 | Code | 原因 |
|--------|------|-------|
| 401 | `unauthenticated` | 没有凭证 |
| 403 | `project_required` | 没有项目的 API 密钥或 workload |
| 403 | `forbidden` | 调用方在该项目上没有 owner 角色 |
