# Files

Files 将文件存储在 **bucket** 中。bucket 属于某个项目，每个文件通过它在 bucket 内的名称寻址，名称是类似 `img/logo.png` 的路径。API 位于 `https://files.hola.cloud`；bucket 也可以在你自己的 host 上发布为网站。

## 认证

每个 `/v1` 端点都需要项目的凭证，Glue 会在转发请求之前验证它：项目 API 密钥、带 `X-Project: <project-id>` 的控制台会话，或 lambda、容器的 workload 凭证。

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

- bucket 属于创建它的凭证所在的项目（`project_id`）。文件属于其 bucket 所在的项目。
- 项目的任何身份都可以读取 bucket 和文件。创建 bucket、上传和删除需要 owner 角色（目前每个成员和每个项目 API 密钥都是 owner）；否则返回 `403 forbidden`。
- 其他项目的 bucket 返回 `404`。没有项目的凭证会收到 `403 project_required`。
- 在项目功能出现之前创建的 bucket 仍然对其 `owners` 中的用户可用，需使用会话且不带 `X-Project`。

参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

## 上传、下载和网站

- 使用 `PUT` 上传文件，请求体就是文件的原始内容。上传一个已存在的名称会替换其内容。
- 存储的 `mime_type` 首先按扩展名（`.html`、`.js`、`.css`、`.svg`、`.json`、`.wasm`……）确定，其次按客户端发送的 `Content-Type`，最后按文件的前几个字节。
- 对文件的 `GET` 和 `HEAD` 会返回 `Content-Type`、`Content-Length`、`ETag` 和 `Last-Modified`，并支持 `If-None-Match`/`If-Modified-Since`（`304`）和 `Range`（`206`）。
- 从 `files.hola.cloud` 下载的内容带有 `Content-Security-Policy: sandbox`：上传的 HTML 页面无法在那里运行脚本。若要从 bucket 发布网站，请在你自己的 host 上通过 `static` router 提供服务。参见[路由和静态网站](/zh/docs/platform/routing/)。

## 数据模型

Bucket：`id`、`project_id`、`created_timestamp`、`owners`、`name`、`description`。

文件：`id`、`uuid`、`project_id`、`created_timestamp`、`updated_timestamp`、`owners`、`status`、`size`、`name`、`bucket`、`hash_md5`、`hash_sha256`、`mime_type`。

时间戳是 Unix 纳秒。`owners` 包含创建该资源的凭证背后的用户（对于 API 密钥，是创建该密钥的用户）。

## API

| 方法 | 路径 | 描述 |
|--------|------|-------------|
| GET | `/v1/buckets` | 列出项目的 bucket |
| POST | `/v1/buckets` | 创建 bucket |
| GET | `/v1/buckets/{bucket_id}` | 获取 bucket |
| DELETE | `/v1/buckets/{bucket_id}` | 删除 bucket |
| GET | `/v1/buckets/{bucket_id}/list/{prefix}` | 列出名称以 `prefix` 开头的文件 |
| PUT | `/v1/buckets/{bucket_id}/files/{name}` | 上传或替换文件 |
| GET | `/v1/buckets/{bucket_id}/files/{name}` | 下载文件，或使用 `?metadata` 获取其 JSON |
| HEAD | `/v1/buckets/{bucket_id}/files/{name}` | 下载的标头，不含响应体 |
| DELETE | `/v1/buckets/{bucket_id}/files/{name}` | 删除文件 |
| GET | `/version`、`/openapi.json` | 服务版本和 OpenAPI 规范，无需凭证 |

`PATCH /v1/buckets/{bucket_id}` 已注册，但不执行任何操作：目前还不能重命名 bucket。

从[入门](/zh/docs/files/v1/getting-started/)开始，或前往 [API 参考](/zh/docs/files/v1/api-reference/)。
