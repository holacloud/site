# 队列 API 参考

基础 URL：`https://queues.hola.cloud`

## 认证

发送项目 API 密钥的标头 `Api-Key` 和 `Api-Secret`，或使用带有 `X-Project: <project-id>` 的控制台会话。在 HolaCloud 上运行的代码可以使用其 workload 凭证（`Authorization: Bearer ...`）。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

```bash
curl "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

所有 `/v1` 端点都作用于调用方的项目，队列名称只在项目内唯一。列出和查看队列及客户端需要项目的身份；创建、删除、写入和读取需要 owner 角色（目前每个成员和每个项目 API 密钥都是 owner）。

## 端点

| 方法 | 路径 | 描述 |
|--------|------|-------------|
| POST | `/v1/queues` | [创建队列](/zh/docs/queues/v1/api-reference/create-queue/) |
| GET | `/v1/queues` | [列出队列](/zh/docs/queues/v1/api-reference/list-queues/) |
| GET | `/v1/queues/{name}` | [获取队列](/zh/docs/queues/v1/api-reference/get-queue/) |
| DELETE | `/v1/queues/{name}` | [删除队列](/zh/docs/queues/v1/api-reference/delete-queue/)（未实现） |
| POST | `/v1/queues/{name}:write` | [写入消息](/zh/docs/queues/v1/api-reference/write-messages/) |
| GET | `/v1/queues/{name}:read` | [读取消息](/zh/docs/queues/v1/api-reference/read-messages/) |
| GET | `/v1/clients` | [列出客户端](/zh/docs/queues/v1/api-reference/list-clients/) |
| GET | `/me` | [调用方的身份](/zh/docs/queues/v1/api-reference/me/) |
| GET | `/release` | [服务版本](/zh/docs/queues/v1/api-reference/release/)（公开） |
| GET | `/openapi.json` | [OpenAPI 规范](/zh/docs/queues/v1/api-reference/openapi/)（公开） |

## 错误

认证、权限和校验错误的响应体如下：

```json
{
  "error": {
    "code": "forbidden",
    "message": "only owners of the project can modify or consume its queues",
    "docs_url": "https://hola.cloud/docs/projects"
  }
}
```

| 状态码 | `code` | 何时 |
|--------|--------|------|
| 400 | `invalid_queue_name` | 名称为空，或名称中包含 `/` |
| 401 | `unauthenticated` | 没有凭证 |
| 403 | `project_required` | 会话未带 `X-Project` |
| 403 | `forbidden` | 该操作需要 owner 角色 |
| 409 | `queue_exists` | 项目中已有同名队列 |

未知的队列返回 `404`，响应体为 `{"error": {"message": "queue 'jobs' does not exist", ...}}`。
