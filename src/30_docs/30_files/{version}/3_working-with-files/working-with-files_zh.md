# 使用文件

文件通过 `/files/` 之后的名称寻址。名称可以包含 `/`（`img/logo.png`），但并没有真正的目录：列出文件时按 `/list/` 之后的前缀过滤名称。名称会按 URL 解码，因此 `my%20file.txt` 就是 `my file.txt`。

项目的任何身份都可以下载和列出文件；上传和删除需要 owner 角色（`403 forbidden`）。

## 上传文件

请求体按原样存储（不是 multipart 表单）：

```bash
curl -X PUT "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary @logo.png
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

- 上传一个已存在的名称会替换其内容，并保留其 `id` 和 `created_timestamp`。读取方得到的要么是旧版本，要么是新版本，绝不会是两者的混合。
- `mime_type` 首先按扩展名确定，其次按请求的 `Content-Type`（`application/octet-stream`、`application/x-www-form-urlencoded` 和 `multipart/form-data` 除外），最后按内容的前几个字节。

## 下载文件

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -o logo.png
```

响应带有 `Content-Type`（按扩展名，否则为存储的 `mime_type`）、`Content-Length`、`ETag`（内容的 SHA-256）和 `Last-Modified`，以及 `Content-Security-Policy: sandbox` 和 `X-Content-Type-Options: nosniff`。条件请求返回 `304`，`Range` 请求返回 `206`：

```bash
curl -i "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H 'If-None-Match: "9b1d4e7a2c5f8e0b3a6d9c2f5e8b1a4d7c0f3e6b9a2d5c8f1e4b7a0d3c6f9e2b"'
```

## 获取文件的元数据

`?metadata` 返回文件对象而不是文件内容：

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

`HEAD` 返回下载的标头，不含响应体：

```bash
curl -I "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 列出文件

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/list/img/" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
[
  {
    "bucket": "bucket-550e8400-e29b-41d4-a716-446655440000",
    "created_timestamp": 1782045720000000000,
    "hash_md5": "3f2a9c0d7b1e4f6a8c5d2e9b0a7f1c34",
    "hash_sha256": "9b1d4e7a2c5f8e0b3a6d9c2f5e8b1a4d7c0f3e6b9a2d5c8f1e4b7a0d3c6f9e2b",
    "id": "file-2c7e5a1b-8d4f-4e3a-9b6c-5d8e7f9a0b1c",
    "mime_type": "image/png",
    "name": "img/logo.png",
    "owners": ["user-123"],
    "project_id": "project-123",
    "size": 24576,
    "status": "available",
    "updated_timestamp": 1782045720000000000
  }
]
```

## 删除文件

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应为 `200`，响应体为空；不存在的文件返回 `404`。

若要将 bucket 中的文件作为网站提供服务，参见[路由和静态网站](/zh/docs/platform/routing/)。
