# 入门

本指南会创建一个 bucket，上传一个文件，列出并下载它，最后清理。你需要一个项目 API 密钥：在控制台中创建（**project > API keys**），并将其保存在两个环境变量中。

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

## 1. 创建 bucket

```bash
curl -X POST "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "assets", "description": "Static assets of my app"}'
```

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

`id` 由服务生成；在后续请求中使用它。该 bucket 属于 API 密钥所在的项目，`owners` 包含创建该密钥的用户。

## 2. 上传文件

`PUT` 的请求体就是文件内容，`/files/` 之后的路径就是文件名。

```bash
curl -X PUT "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/hello.txt" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: text/plain" \
  --data-binary "Hello, HolaCloud Files!"
```

```json
{
  "id": "file-9f0b7b3c-1d2e-4a5f-8b9c-0123456789ab",
  "uuid": "9f0b7b3c-1d2e-4a5f-8b9c-0123456789ab",
  "project_id": "project-123",
  "created_timestamp": 1782045660000000000,
  "updated_timestamp": 1782045660000000000,
  "owners": ["user-123"],
  "status": "available",
  "size": 23,
  "name": "hello.txt",
  "bucket": "bucket-550e8400-e29b-41d4-a716-446655440000",
  "hash_md5": "6b2777fd4d4a919c51e742941ebc9fde",
  "hash_sha256": "bfc39ccbd19f084a41654cf183199d820c49e33556fa549108dd6c299fa1b957",
  "mime_type": "text/plain; charset=utf-8"
}
```

## 3. 列出文件

`/list/` 之后的路径是一个前缀；只写 `/list/` 会列出 bucket 中的所有文件。

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/list/" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
[
  {
    "bucket": "bucket-550e8400-e29b-41d4-a716-446655440000",
    "created_timestamp": 1782045660000000000,
    "hash_md5": "6b2777fd4d4a919c51e742941ebc9fde",
    "hash_sha256": "bfc39ccbd19f084a41654cf183199d820c49e33556fa549108dd6c299fa1b957",
    "id": "file-9f0b7b3c-1d2e-4a5f-8b9c-0123456789ab",
    "mime_type": "text/plain; charset=utf-8",
    "name": "hello.txt",
    "owners": ["user-123"],
    "project_id": "project-123",
    "size": 23,
    "status": "available",
    "updated_timestamp": 1782045660000000000
  }
]
```

## 4. 下载文件

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/hello.txt" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```
Hello, HolaCloud Files!
```

## 5. 清理

先删除文件，再删除 bucket（删除 bucket 不会删除其中的文件）：

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/hello.txt" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 后续步骤

- [管理 Buckets](/zh/docs/files/v1/managing-buckets/) 和[使用文件](/zh/docs/files/v1/working-with-files/)。
- 在你自己的 host 上将 bucket 发布为网站：[路由和静态网站](/zh/docs/platform/routing/)。
- [API 参考](/zh/docs/files/v1/api-reference/)。
