# 管理 Buckets

bucket 用于对文件分组，属于创建它的凭证所在的项目。bucket 可以创建、列出、读取和删除；目前还不能重命名（`PATCH /v1/buckets/{bucket_id}` 已注册，但不执行任何操作）。

## 创建 bucket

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

- `name` 可选，会去除首尾空白：字母、数字、`_` 和 `-`，最多 64 个字符。没有名称时，使用 bucket 的 `id` 作为名称。
- `description` 可选，最多 4096 个字符。
- 无效的 `name` 或 `description` 会被拒绝（目前返回状态码 `500`，原因在 `error.message` 中）。
- 创建需要项目中的 owner 角色（`403 forbidden`）；没有项目的凭证会收到 `403 project_required`。

## 列出 bucket

返回调用方项目的 bucket；`created_h` 是以日期表示的 `created_timestamp`。

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
[
  {
    "created_h": "2026-06-21T12:40:00Z",
    "created_timestamp": 1782045600000000000,
    "description": "Static assets of my app",
    "id": "bucket-550e8400-e29b-41d4-a716-446655440000",
    "name": "assets",
    "owners": ["user-123"],
    "project_id": "project-123"
  }
]
```

## 获取 bucket

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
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

不存在或属于其他项目的 bucket 返回 `404`。

## 删除 bucket

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应是被删除的 bucket。只会删除 bucket 本身：其中的文件不会被删除，并且之后无法再访问。请先删除文件。

## 将 bucket 发布为网站

可以通过 `static` router 在项目的 host（你的免费子域名或你自己的域名）上将 bucket 作为网站提供服务，它也支持单页应用。Glue 使用只读身份读取 bucket，因此网站永远无法修改它。参见[路由和静态网站](/zh/docs/platform/routing/)。
