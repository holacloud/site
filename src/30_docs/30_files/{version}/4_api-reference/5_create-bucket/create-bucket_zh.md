# 创建 Bucket

`POST /v1/buckets` 在调用方的项目中创建 bucket。

## 认证

项目的 owner。参见[认证](/zh/docs/files/v1/api-reference/)。

## 请求体

| 字段 | 类型 | 描述 |
|-------|------|-------------|
| `name` | string | 可选。字母、数字、`_` 和 `-`，最多 64 个字符；会去除首尾空白。没有名称时使用 `id`。 |
| `description` | string | 可选，最多 4096 个字符。 |

无效的 `name` 或 `description` 会被拒绝，目前返回状态码 `500`。

## 请求

```bash
curl -X POST "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "assets", "description": "Static assets of my app"}'
```

## 响应

```json
{
  "id": "bucket-550e8400-e29b-41d4-a716-446655440000",
  "project_id": "project-123",
  "created_timestamp": 1782045600000000000,
  "owners": ["user-123"],
  "name": "assets",
  "description": "Static assets of my app"
}
```

## 错误

| 状态码 | 描述 |
|--------|-------------|
| 401 | `unauthenticated`：没有有效凭证 |
| 403 | `project_required`：凭证没有项目 |
| 403 | `forbidden`：不是项目的 owner |
| 500 | 存储错误 |
