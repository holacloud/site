# 下载文件

`GET /v1/buckets/{bucket_id}/files/{name}` 返回文件内容，或使用 `?metadata` 返回其元数据。

## 认证

项目的任何身份。参见[认证](/zh/docs/files/v1/api-reference/)。

## 路径参数

| 参数 | 描述 |
|-----------|-------------|
| `bucket_id` | bucket id |
| `name` | 文件名，即路径的剩余部分；可以包含 `/` |

## 请求

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -o logo.png
```

## 响应

响应体是文件内容，带有 `Content-Type`（按扩展名，否则为存储的 `mime_type`）、`Content-Length`、`ETag`（内容的 SHA-256）、`Last-Modified`、`Content-Security-Policy: sandbox` 和 `X-Content-Type-Options: nosniff`。`If-None-Match` 和 `If-Modified-Since` 返回 `304`；`Range` 返回 `206`。

使用 `?metadata` 时，响应是文件对象：

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png?metadata" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{
  "id": "file-2c7e5a1b-8d4f-4e3a-9b6c-5d8e7f9a0b1c",
  "uuid": "2c7e5a1b-8d4f-4e3a-9b6c-5d8e7f9a0b1c",
  "project_id": "project-123",
  "created_timestamp": 1782045720000000000,
  "updated_timestamp": 1782045720000000000,
  "owners": ["user-123"],
  "status": "available",
  "size": 24576,
  "name": "img/logo.png",
  "bucket": "bucket-550e8400-e29b-41d4-a716-446655440000",
  "hash_md5": "3f2a9c0d7b1e4f6a8c5d2e9b0a7f1c34",
  "hash_sha256": "9b1d4e7a2c5f8e0b3a6d9c2f5e8b1a4d7c0f3e6b9a2d5c8f1e4b7a0d3c6f9e2b",
  "mime_type": "image/png"
}
```

## 错误

| 状态码 | 描述 |
|--------|-------------|
| 401 | `unauthenticated`：没有有效凭证 |
| 404 | `NotFound`：bucket 不存在或属于其他项目 |
| 404 | `FileNotFound`：文件不存在 |
| 500 | 存储错误 |
