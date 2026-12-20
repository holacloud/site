# Files

HolaCloud Files 提供用于在 bucket 中存储文件的 REST API。Bucket 用于对文件分组，每个文件通过 `/files/` 之后的路径寻址，或通过 `/list/` 之后的前缀进行过滤。

## 认证

请求经由 Glue，Glue 验证凭证并转发签名身份。在每个 `/v1` 端点上使用项目 API 密钥：

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Bucket 属于调用方的项目（`project_id`），文件属于其 bucket 所在的项目。项目的每个成员都可以读取它们，owner 可以修改它们。在项目功能出现之前创建的 bucket 仍然对其 `owners` 中的用户可用，需使用会话。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

## 上传、下载和网站

- 上传与现有文件同名的文件会替换其内容。
- 存储的 `mime_type` 首先按扩展名（`.html`、`.js`、`.css`、`.svg`、`.json`、`.wasm`……）确定，其次按客户端发送的 `Content-Type`，最后按文件的前几个字节。
- 对文件的 `GET` 和 `HEAD` 会返回 `Content-Type`、`Content-Length`、`ETag` 和 `Last-Modified`，并支持 `If-None-Match`/`If-Modified-Since`（`304`）和 `Range`（`206`）。
- 从 `files.hola.cloud` 下载的内容带有 `Content-Security-Policy: sandbox`：上传的 HTML 页面无法在那里运行脚本。若要从 bucket 发布网站，请在你自己的 host 上通过 Glue 的 `static` router 提供服务。参见[路由和静态网站](/zh/docs/platform/routing/)。

## 数据模型

Bucket 对象使用这些字段：`id`、`project_id`、`created_timestamp`、`owners`、`name` 和 `description`。

文件对象使用这些字段：`id`、`uuid`、`created_timestamp`、`updated_timestamp`、`owners`、`status`、`size`、`name`、`bucket`、`hash_md5`、`hash_sha256` 和 `mime_type`。

## API 参考

所有端点都位于基础 URL `https://files.hola.cloud` 下。

| 方法 | 路径 | 描述 |
|--------|------|-------------|
| GET | `/v1/buckets` | 列出调用方项目的 bucket |
| POST | `/v1/buckets` | 创建 bucket |
| GET | `/v1/buckets/{bucket_id}` | 获取 bucket 详情 |
| PATCH | `/v1/buckets/{bucket_id}` | 未实现 |
| DELETE | `/v1/buckets/{bucket_id}` | 删除 bucket |
| GET | `/v1/buckets/{bucket_id}/list/*` | 列出 bucket 中的文件，可选择按前缀过滤 |
| PUT | `/v1/buckets/{bucket_id}/files/*` | 上传文件 |
| GET | `/v1/buckets/{bucket_id}/files/*` | 下载文件，或使用 `?metadata` 返回 JSON 元数据 |
| DELETE | `/v1/buckets/{bucket_id}/files/*` | 删除文件 |
| HEAD | `/v1/buckets/{bucket_id}/files/*` | 返回文件标头 |
