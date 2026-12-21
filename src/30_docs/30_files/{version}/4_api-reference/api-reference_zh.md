# Files API 参考

基础 URL：`https://files.hola.cloud`

## 认证

每个 `/v1` 端点都需要项目的凭证：项目 API 密钥标头（`Api-Key` 和 `Api-Secret`）、带 `X-Project: <project-id>` 的控制台会话，或 workload 凭证（`Authorization: Bearer holawl1...`）。读取需要项目的任何身份；创建、上传和删除需要 owner 角色。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 端点

| 方法 | 路径 | 描述 |
|--------|------|-------------|
| GET | `/v1/buckets` | [列出 bucket](/zh/docs/files/v1/api-reference/list-buckets/) |
| POST | `/v1/buckets` | [创建 bucket](/zh/docs/files/v1/api-reference/create-bucket/) |
| GET | `/v1/buckets/{bucket_id}` | [获取 bucket](/zh/docs/files/v1/api-reference/get-bucket/) |
| DELETE | `/v1/buckets/{bucket_id}` | [删除 bucket](/zh/docs/files/v1/api-reference/delete-bucket/) |
| GET | `/v1/buckets/{bucket_id}/list/{prefix}` | [列出文件](/zh/docs/files/v1/api-reference/list-files/) |
| PUT | `/v1/buckets/{bucket_id}/files/{name}` | [上传文件](/zh/docs/files/v1/api-reference/upload-file/) |
| GET | `/v1/buckets/{bucket_id}/files/{name}` | [下载文件](/zh/docs/files/v1/api-reference/download-file/) |
| HEAD | `/v1/buckets/{bucket_id}/files/{name}` | [文件标头](/zh/docs/files/v1/api-reference/file-metadata/) |
| DELETE | `/v1/buckets/{bucket_id}/files/{name}` | [删除文件](/zh/docs/files/v1/api-reference/delete-file/) |
| GET | `/version` | 服务版本（文本），无需凭证 |
| GET | `/openapi.json` | OpenAPI 规范，无需凭证 |

`PATCH /v1/buckets/{bucket_id}` 已注册，但不执行任何操作。

`{name}` 和 `{prefix}` 是路径的剩余部分，可以包含 `/`。

## 对象

| Bucket 字段 | 描述 |
|---|---|
| `id` | `bucket-<uuid>`，自动生成 |
| `project_id` | bucket 所属的项目（项目功能出现之前创建的 bucket 为空） |
| `created_timestamp` | Unix 纳秒 |
| `owners` | 创建者的用户 id |
| `name` | 名称（创建时未提供名称则为 `id`） |
| `description` | 描述 |

| 文件字段 | 描述 |
|---|---|
| `id` | `file-<uuid>`，替换文件时保持不变 |
| `uuid` | 所存储内容的 id；每次上传都会改变 |
| `project_id` | bucket 所属的项目 |
| `created_timestamp`、`updated_timestamp` | Unix 纳秒 |
| `owners` | 创建者的用户 id |
| `status` | 上传完成后为 `available`（上传期间为 `uploading`） |
| `size` | 字节数 |
| `name` | bucket 内的名称，例如 `img/logo.png` |
| `bucket` | bucket id |
| `hash_md5`、`hash_sha256` | 内容的十六进制哈希 |
| `mime_type` | 存储的类型，参见[上传文件](/zh/docs/files/v1/api-reference/upload-file/) |

## 错误

认证和权限错误使用平台的格式：

```json
{"error": {"code": "forbidden", "message": "you are not allowed to modify this resource", "hint": "only owners of the project can modify its buckets and files"}}
```

其他错误的格式为 `{"error": {"name": ..., "message": ...}}`：

```json
{"error": {"name": "NotFound", "message": "Bucket not found"}}
```

| 状态码 | 错误 | 原因 |
|---|---|---|
| 401 | `unauthenticated` | 没有凭证，或凭证无效 |
| 403 | `project_required` | 凭证没有项目 |
| 403 | `forbidden` | 不是项目的 owner（写操作） |
| 404 | `NotFound` | bucket 不存在或属于其他项目 |
| 404 | `FileNotFound` | 文件不存在 |
| 409 | | bucket 已存在 |
| 500 | | bucket 名称或描述无效，或存储错误 |
