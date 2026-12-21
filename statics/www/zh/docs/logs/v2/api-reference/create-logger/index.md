# 创建 Logger

`POST /v1/loggers` 在调用方的项目中创建一个 manual logger。需要 owner 角色。

## 请求体

| 字段 | 类型 | 描述 |
|-------|------|-------------|
| `name` | string | logger 的名称 |

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "app"}'
```

## 响应

`200 OK`，返回新的 logger：

```json
{
  "id": "logger-5f0c2b9e-8f3a-4c41-9d0e-2a7b6c1d3e4f",
  "name": "app",
  "creation_date": "2026-12-20T10:00:00Z",
  "owners": ["user-123"],
  "api_keys": [],
  "usage": {
    "bytes_sent": 0,
    "bytes_received": 0,
    "bytes_filtered": 0,
    "num_ingests": 0,
    "num_filters": 0
  },
  "project_id": "project-123",
  "kind": "manual",
  "archive_limit": 1073741824
}
```

`owners` 包含发起调用的用户（如果是 API 密钥，则为密钥的创建者）。它仅供参考：访问权限按项目判定。

## 错误

| 状态码 | 何时 |
|--------|------|
| 401 | 没有凭证 |
| 403 | 没有项目（`project_required`），或调用方不是 owner（`forbidden`） |
