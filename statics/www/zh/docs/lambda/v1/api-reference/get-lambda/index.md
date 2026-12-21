# 获取 Lambda

`GET /api/v0/lambdas/{lambda_id}` 返回一个 lambda，包括其代码。

Lambda 所属项目的任何身份都可以读取它。参见[认证](../)。

## 路径参数

| 参数 | 类型 | 说明 |
|-----------|------|-------------|
| `lambda_id` | string | Lambda 标识符 |

## 示例

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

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

| 状态 | 响应体 | 原因 |
|--------|------|-------|
| 401 | `{"error": {"code": "unauthenticated", ...}}` | 没有凭证 |
| 403 | `{"error": {"code": "forbidden", ...}}` | Lambda 属于其他项目 |
| 404 | `{"error": "Lambda '<id>' not found"}` | 没有该 id 的 lambda |
