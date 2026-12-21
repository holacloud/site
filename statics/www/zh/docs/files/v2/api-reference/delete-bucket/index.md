# 删除 Bucket

`DELETE /v1/buckets/{bucket_id}` 删除 bucket。其中的文件不会被删除，并且之后无法再访问：请先删除它们。

## 认证

项目的 owner。参见[认证](/zh/docs/files/v1/api-reference/)。

## 路径参数

| 参数 | 描述 |
|-----------|-------------|
| `bucket_id` | bucket id |

## 请求

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

被删除的 bucket：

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
| 403 | `forbidden`：不是项目的 owner |
| 404 | `NotFound`：bucket 不存在或属于其他项目 |
| 500 | 存储错误 |
