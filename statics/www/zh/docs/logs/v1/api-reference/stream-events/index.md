# 流式传输事件

`GET /v1/loggers/{id}/events` 返回存储事件的 logger（例如[项目 logger](/zh/docs/platform/project-logs/)）中的事件。manual logger 请使用[过滤日志](/zh/docs/logs/v1/api-reference/filter-logs/)。

## 查询参数

| 参数 | 描述 |
|-----------|-------------|
| `format` | `ndjson`（默认）或 `text` |
| `regex` | 作用于消息的 Go（RE2）正则表达式。重复该参数可要求同时满足多个 |
| `follow` | Flag：保持连接打开并发送新事件 |

`$HOLA_LOGGER_ID` 是项目 logger 的 id：`logger-` 加上去掉 `project-` 前缀的项目 id（在 shell 中：`HOLA_LOGGER_ID=logger-${HOLA_PROJECT_ID#project-}`）。

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$HOLA_LOGGER_ID/events?format=ndjson" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

使用 `ndjson`（`application/x-ndjson`）时，每个事件一个对象：其元数据加上 `message`。

```
{"level":"info","logger_id":"logger-123","message":"payment received","project_id":"project-123","recv_ts":"2026-12-20T10:15:02.123456Z","request_id":"9f1c2d3e","source":"billing"}
```

使用 `text` 时，每个事件一行：`<recv_ts> <source> <level> <message>`。

```
2026-12-20T10:15:02.123456Z billing info payment received
```

## 错误

| 状态码 | 何时 |
|--------|------|
| 400 | `regex` 无效或 `format` 不受支持 |
| 401 | 没有凭证 |
| 403 | logger 属于其他项目，或已被封禁 |
