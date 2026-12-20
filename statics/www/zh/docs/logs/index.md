# InstantLogs

InstantLogs 提供用于原始字节摄入以及流式传输/过滤的 HTTP logger。

## 认证

请求经由 Glue，Glue 验证凭证并转发签名身份。在任何端点上都可以使用项目 API 密钥（`Api-Key`/`Api-Secret`）或带有 `X-Project` 的会话。Logger 属于某个项目：项目的任何身份都可以读取它们并向其摄入数据，只有项目 owner 才能创建或删除 logger。每个 logger 单独的 API 密钥和 owner 仍然可用，但已被弃用：请使用项目 API 密钥。

## 项目 Logger

每个项目都有一个默认 logger：`logger-project-<project-id>`，按需创建且无法删除。平台会将项目的 lambda、Run 容器的日志以及 Glue 的访问日志发送到这里，并附带 `source`、`level` 和 `request_id` 等元数据。参见[项目日志](/zh/docs/platform/project-logs/)。

```bash
echo "hello" | curl -X POST "https://instantlogs.hola.cloud/v1/ingest" \
  -H "Api-Key: $HOLA_API_KEY" -H "Api-Secret: $HOLA_API_SECRET" --data-binary @-
```

## API 概览

| 方法 | 路径 | 描述 |
|--------|------|-------------|
| GET | `/v1/project/logger` | 调用方项目的默认 logger，不存在时自动创建 |
| POST | `/v1/ingest` | 向项目 logger 追加内容，每行一个事件（`?source=`、`?level=`） |
| GET | `/v1/loggers` | 项目的 logger 列表，项目 logger 排在首位 |
| POST | `/v1/loggers` | 在调用方的项目中创建一个手动 logger |
| GET | `/v1/loggers/{id}` | 获取 logger 详情，包括 owner 和 API 密钥 |
| DELETE | `/v1/loggers/{id}` | 删除 logger |
| POST | `/v1/loggers/{id}/ingest` | 摄入原始请求字节，返回 `{ "n": bytes }` |
| GET | `/v1/loggers/{id}/filter?regex=...` | 流式返回匹配正则表达式的条目 |
| GET | `/v1/loggers/{id}/events` | 流式返回事件；只要存在 `follow` 参数即启用跟随 |
| GET | `/v1/loggers/{id}/stats` | 获取运行时统计信息 |
| POST | `/v1/loggers/{id}/apiKeys` | 创建 logger API 密钥（已弃用） |
| DELETE | `/v1/loggers/{id}/apiKeys/{apiKey}` | 删除 logger API 密钥（已弃用） |
| POST | `/v1/ingest/events` | 仅限平台服务：按 `metadata.project_id` 路由到各项目 logger 的 logframe 事件，返回 `events` 和 `bytes` |
