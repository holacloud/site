# 文件 Headers

`HEAD /v1/buckets/{bucket_id}/files/{name}` 返回下载的标头，不含响应体。

## 认证

项目的任何身份。参见[认证](/zh/docs/files/v1/api-reference/)。

## 路径参数

| 参数 | 描述 |
|-----------|-------------|
| `bucket_id` | bucket id |
| `name` | 文件名，即路径的剩余部分；可以包含 `/` |

## 请求

```bash
curl -I "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

```http
HTTP/1.1 200 OK
Accept-Ranges: bytes
Content-Length: 24576
Content-Security-Policy: sandbox
Content-Type: image/png
Etag: "9b1d4e7a2c5f8e0b3a6d9c2f5e8b1a4d7c0f3e6b9a2d5c8f1e4b7a0d3c6f9e2b"
Last-Modified: Sun, 21 Jun 2026 12:42:00 GMT
X-Content-Type-Options: nosniff
```

## 错误

| 状态码 | 描述 |
|--------|-------------|
| 401 | `unauthenticated`：没有有效凭证 |
| 404 | `NotFound`：bucket 不存在或属于其他项目 |
| 404 | `FileNotFound`：文件不存在 |
