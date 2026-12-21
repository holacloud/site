# 删除文件

`DELETE /v1/buckets/{bucket_id}/files/{name}` 删除文件及其内容。

## 认证

项目的 owner。参见[认证](/zh/docs/files/v1/api-reference/)。

## 路径参数

| 参数 | 描述 |
|-----------|-------------|
| `bucket_id` | bucket id |
| `name` | 文件名，即路径的剩余部分；可以包含 `/` |

## 请求

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

`200`，响应体为空。

## 错误

| 状态码 | 描述 |
|--------|-------------|
| 401 | `unauthenticated`：没有有效凭证 |
| 403 | `forbidden`：不是项目的 owner |
| 404 | `NotFound`：bucket 不存在或属于其他项目 |
| 404 | `FileNotFound`：文件不存在 |
| 500 | 存储错误 |
