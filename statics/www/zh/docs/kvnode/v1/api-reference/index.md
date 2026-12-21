# KVNode API 参考

基础 URL：`https://kvnode.hola.cloud`

| 方法 | 路径 | 说明 |
|--------|------|-------------|
| GET | [/v1/collections](/zh/docs/kvnode/v1/api-reference/list-collections/) | 列出项目的 collection |
| POST | [/v1/collections/{collection}](/zh/docs/kvnode/v1/api-reference/create-collection/) | 创建 collection |
| DELETE | [/v1/collections/{collection}](/zh/docs/kvnode/v1/api-reference/delete-collection/) | 删除 collection 及其 key |
| GET | [/v1/collections/{collection}/keys](/zh/docs/kvnode/v1/api-reference/list-keys/) | 列出 key 和值 |
| GET | [/v1/collections/{collection}/keys/{key}](/zh/docs/kvnode/v1/api-reference/get-key/) | 读取 key |
| POST | [/v1/collections/{collection}/keys/{key}](/zh/docs/kvnode/v1/api-reference/set-key/) | 写入 key |
| DELETE | [/v1/collections/{collection}/keys/{key}](/zh/docs/kvnode/v1/api-reference/delete-key/) | 删除 key |
| GET | [/healthz, /livez, /startupz, /readyz](/zh/docs/kvnode/v1/api-reference/health-check/) | 健康探针（公开） |

`GET` 路由也响应 `HEAD`。其他方法会得到 `405 method_not_allowed` 并带有 `Allow` 标头，未知路径返回 `404 not_found`。

## 认证

数据端点（`/v1/collections...`）需要通过 Glue 发送的项目凭证：项目 API 密钥（`Api-Key` 和 `Api-Secret` 标头）、带 `X-Project` 的控制台会话，或 workload 凭证。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

```bash
curl "https://kvnode.hola.cloud/v1/collections" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

- collection 属于凭证所在的项目；其他项目的 collection 不可见（`404`）。
- 读取（`GET`、`HEAD`）需要该项目的任意身份。写入和删除需要 owner 角色，目前每个成员和每个项目 API 密钥都拥有该角色。
- 健康探针是公开的。

## 运维端点

`GET /v1/status`、`GET /v1/metrics`、`GET /metrics`（Prometheus）和 `POST /v1/replicate`（节点之间的复制流）供服务的运维人员使用。它们需要 KVNode 自己的运维令牌；项目凭证会收到 `403 forbidden`。

## 错误

认证、路由和项目错误使用平台格式：

```json
{"error": {"code": "project_required", "message": "...", "hint": "...", "docs_url": "..."}}
```

| 状态码 | Code | 含义 |
|--------|------|---------|
| 401 | `unauthenticated` | 没有凭证，或凭证无效 |
| 403 | `project_required` | 凭证没有项目（会话未带 `X-Project`） |
| 403 | `forbidden` | 不是项目的 owner，或访问的是运维端点 |
| 400 | `invalid_collection` | collection 名称对该项目来说过长 |
| 404 | `not_found` | 该路径下没有端点 |
| 405 | `method_not_allowed` | 该路径不支持此方法 |

数据错误的格式为 `{"ok": false, "error": "<code>", "message": "..."}`：

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `invalid_json` | 请求体不是 `{"value": <JSON>}` |
| 400 | `invalid_collection`、`invalid_key` | collection 名称或 key 无效 |
| 400 | `invalid_precondition` | `If-Match`、`If-None-Match` 或 `Idempotency-Key` 格式错误 |
| 404 | `not_found` | key 不存在 |
| 404 | `missing_collection` | collection 不存在 |
| 409 | `idempotency_conflict` | `Idempotency-Key` 被用于不同的请求 |
| 409 | `collection_busy` | collection 有待处理的写入；请重试删除 |
| 412 | `version_conflict` | `If-Match` 或 `If-None-Match: *` 前置条件失败 |
| 413 | `value_too_large`、`body_too_large` | 值超过 1 MiB，或请求体超过 2 MiB |
| 507 | `dataset_capacity_exceeded` | 节点已满 |
| 502 | `parent_unavailable` | 节点无法转发该写入 |
| 500 | `internal_error` | 意外错误 |
