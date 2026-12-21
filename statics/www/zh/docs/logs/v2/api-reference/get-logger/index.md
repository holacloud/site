# 获取 Logger

`GET /v1/loggers/{id}` 返回调用方项目中的一个 logger。对于被平台封禁的 logger 也可用，以便查看 `banned`。

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

```json
{
  "id": "logger-5f0c2b9e-8f3a-4c41-9d0e-2a7b6c1d3e4f",
  "name": "app",
  "creation_date": "2026-12-20T10:00:00Z",
  "owners": ["user-123"],
  "api_keys": [],
  "usage": {
    "bytes_sent": 11,
    "bytes_received": 17,
    "bytes_filtered": 17,
    "num_ingests": 1,
    "num_filters": 1
  },
  "project_id": "project-123",
  "kind": "manual",
  "archive_limit": 1073741824,
  "archive": {
    "bytes": 0,
    "limit": 1073741824,
    "blocks": 0
  }
}
```

| 字段 | 描述 |
|-------|-------------|
| `kind` | `project`（项目 logger）或 `manual` |
| `usage` | 自 logger 创建以来的字节数和请求数 |
| `archive_limit` | 磁盘上保留的归档字节数 |
| `archive` | 已使用的归档：字节数和块数 |
| `banned` | 仅当平台封禁了该 logger 时出现：`date`、`reason`、`by` |
| `owners`、`api_keys` | 已弃用的 logger 级访问 |

## 错误

| 状态码 | 何时 |
|--------|------|
| 401 | 没有凭证 |
| 403 | logger 属于其他项目 |
