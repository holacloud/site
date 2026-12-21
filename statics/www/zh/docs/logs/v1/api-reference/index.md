# InstantLogs API 参考

基础 URL：`https://instantlogs.hola.cloud`

## 认证

发送项目 API 密钥的标头 `Api-Key` 和 `Api-Secret`，或使用带有 `X-Project: <project-id>` 的控制台会话。在 HolaCloud 上运行的代码可以使用其 workload 凭证（`Authorization: Bearer ...`）。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

```bash
curl "https://instantlogs.hola.cloud/v1/loggers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

logger 属于创建它的身份所在的项目：

- 项目的任何身份都可以列出和读取其 logger，并向其摄入数据。
- 创建和删除 logger，以及管理其已弃用的 API 密钥和 owner，需要 owner 角色（目前每个成员和每个项目 API 密钥都是 owner）。
- 在项目出现之前创建的 logger 没有 `project_id`：它们仍可供其 `owners` 中的用户使用，需使用会话且不带 `X-Project`。

## 端点

| 方法 | 路径 | 描述 |
|--------|------|-------------|
| GET | `/v1/project/logger` | 调用方的[项目 logger](/zh/docs/platform/project-logs/)，不存在时创建 |
| POST | `/v1/ingest` | 向[项目 logger](/zh/docs/platform/project-logs/) 追加事件 |
| GET | `/v1/loggers` | [列出 logger](/zh/docs/logs/v1/api-reference/list-loggers/) |
| POST | `/v1/loggers` | [创建 logger](/zh/docs/logs/v1/api-reference/create-logger/) |
| GET | `/v1/loggers/{id}` | [获取 logger](/zh/docs/logs/v1/api-reference/get-logger/) |
| DELETE | `/v1/loggers/{id}` | [删除 logger](/zh/docs/logs/v1/api-reference/delete-logger/) |
| POST | `/v1/loggers/{id}/ingest` | [摄入日志](/zh/docs/logs/v1/api-reference/ingest-logs/) |
| GET | `/v1/loggers/{id}/filter` | [过滤日志行](/zh/docs/logs/v1/api-reference/filter-logs/) |
| GET | `/v1/loggers/{id}/events` | [流式传输事件](/zh/docs/logs/v1/api-reference/stream-events/) |
| GET | `/v1/loggers/{id}/stats` | [Logger 统计](/zh/docs/logs/v1/api-reference/logger-stats/) |
| GET | `/v1/loggers/{id}/archive` | [列出归档块](/zh/docs/logs/v1/api-reference/archive/) |
| GET | `/v1/loggers/{id}/archive/{block}` | [下载归档块](/zh/docs/logs/v1/api-reference/archive/) |
| POST | `/v1/loggers/{id}/apiKeys` | [创建 logger API 密钥](/zh/docs/logs/v1/api-reference/create-logger-apikey/)（已弃用） |
| DELETE | `/v1/loggers/{id}/apiKeys/{apiKey}` | [删除 logger API 密钥](/zh/docs/logs/v1/api-reference/delete-logger-apikey/)（已弃用） |
| POST | `/v1/loggers/{id}/owners` | [添加 owner](/zh/docs/logs/v1/api-reference/add-owner/)（已弃用） |
| DELETE | `/v1/loggers/{id}/owners/{ownerId}` | [移除 owner](/zh/docs/logs/v1/api-reference/delete-owner/)（已弃用） |

`GET /release`（版本号）和 `GET /openapi.json`（OpenAPI 规范）是公开的。`POST /v1/ingest/events` 和 `/v1/xadmin/...` 仅供平台使用。

## 错误

认证和权限错误的响应体如下：

```json
{
  "error": {
    "code": "project_required",
    "message": "this endpoint acts on a project and none was selected",
    "hint": "use a project API key, or send the X-Project header with a project you belong to"
  }
}
```

| 状态码 | `code` | 何时 |
|--------|--------|------|
| 401 | `unauthenticated` | 没有凭证 |
| 403 | `project_required` | 会话未带 `X-Project` |
| 403 | `forbidden` | logger 属于其他项目，或该操作需要 owner 角色 |
| 403 | `logger_banned` | logger 已被平台封禁：只有 `GET /v1/loggers/{id}` 可用 |

未知的 logger id 返回 `500`，错误消息以 `not found` 结尾。
