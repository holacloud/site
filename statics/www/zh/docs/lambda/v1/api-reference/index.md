# Lambda API 参考

Base URL：`https://lambda.hola.cloud`

## 认证

除 `GET /openapi` 外，所有端点都需要由 Glue 解析的凭证：项目 API 密钥（`Api-Key` + `Api-Secret` 请求头）、带 `X-Project: <project-id>` 的控制台会话，或 workload 凭证（`Authorization: Bearer holawl1...`）。你创建的 lambda 属于该项目。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

不带 `X-Project` 的会话只能看到在项目功能出现之前创建的 lambda（已弃用）。项目的任何身份都可以读取和运行其 lambda；创建、修改和删除需要 owner 角色（项目 API 密钥和成员都拥有该角色）。

Lambda 的公开路由不属于此 API：它们在项目的 host 上提供（参见[调用 Lambda 函数](../invoking-functions/)）。

## Lambda 对象

| 字段 | 类型 | 说明 |
|-------|------|-------------|
| `id` | string | Lambda 标识符（UUID） |
| `created_timestamp` | number | 创建时间，自 Unix 纪元起的纳秒数 |
| `owner` | string | 创建它的用户（对于 API 密钥，为创建该密钥的用户） |
| `project_id` | string | 它所属的项目（在项目功能出现之前创建的 lambda 为空） |
| `name` | string | Lambda 名称 |
| `language` | string | `javascript`、`static-html`、`static-css` 或 `static-js` |
| `code` | string | 源码或静态内容 |
| `method` | string | 其路由的 HTTP 方法，或用 `*` 表示任意方法 |
| `path` | string | 其路由的 HTTP 路径，例如 `/api/items/{id}` |

## 端点

| 方法 | 路径 | 说明 |
|--------|------|-------------|
| POST | [`/api/v0/lambdas`](create-lambda/) | 创建 lambda |
| GET | [`/api/v0/lambdas`](list-lambdas/) | 列出项目的 lambda |
| GET | [`/api/v0/lambdas/{lambda_id}`](get-lambda/) | 按 id 获取 lambda |
| PATCH | [`/api/v0/lambdas/{lambda_id}`](modify-lambda/) | 修改 lambda |
| DELETE | [`/api/v0/lambdas/{lambda_id}`](delete-lambda/) | 删除 lambda |
| ANY | [`/api/v0/run/{lambda_id}`](run-lambda-admin/) | 运行 lambda，以 JSON 返回其输出和日志 |
| ANY | [`/run/{lambda_id}`](run-lambda/) | 运行 lambda，按原样返回其响应 |
| ANY | [`/mux/{project_id}/*`](mux-router/) | 预览项目的路由（仅限你自己的 lambda） |
| GET | [`/ongoing`](ongoing/) | 列出项目中正在运行的 lambda 调用 |
| GET | [`/me`](me/) | 调用方的身份 |
| GET | [`/openapi`](openapi/) | 该 API 的 OpenAPI 文档 |

## 错误

认证和权限错误的响应体如下：

```json
{"error": {"code": "forbidden", "message": "lambda '6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b' not allowed", "hint": "select the project the lambda belongs to (X-Project header or a project API key)"}}
```

| 状态 | Code | 原因 |
|--------|------|-------|
| 401 | `unauthenticated` | 没有凭证 |
| 403 | `project_required` | 没有项目的 API 密钥或 workload |
| 403 | `forbidden` | Lambda 属于其他项目，或缺少 owner 角色 |
| 404 | | `{"error": "Lambda '<id>' not found"}` |
| 400 | `lambda_compile_error` | 代码无法编译（创建和修改） |
| 400 | | 代码无法编译（运行端点）：`{"error": "<message>"}` |
| 502 | | 无法读取或保存 lambda：`{"error": "<message>"}` |
