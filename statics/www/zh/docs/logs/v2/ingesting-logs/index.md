# 摄入日志

## 写入 manual logger

`POST /v1/loggers/{id}/ingest` 按原样存储请求体。各行以 `\n` 分隔；一次请求可以发送任意多行。

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/ingest" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary @app.log
```

响应为已存储的字节数：

```json
{"n":18}
```

请使用 `--data-binary`（而不是 `-d`），这样 curl 会保留换行符。

## 写入项目 logger

`POST /v1/ingest` 向调用方的项目 logger 追加数据：每一行都会成为一个事件，`?source=` 和 `?level=` 作为其元数据，平台还会添加 `project_id`、`logger_id`、`recv_ts` 和 `request_id`。详细信息以及携带自定义元数据的分帧格式，参见[项目日志](/zh/docs/platform/project-logs/)。

```bash
echo "payment received" | curl -X POST "https://instantlogs.hola.cloud/v1/ingest?source=billing&level=info" \
  -H "Api-Key: $HOLA_API_KEY" -H "Api-Secret: $HOLA_API_SECRET" --data-binary @-
```

向 `POST /v1/loggers/logger-project-<project-id>/ingest` 发送日志行效果相同。

## 谁可以摄入

logger 所属项目的任何身份：项目 API 密钥、带有 `X-Project` 的成员会话，或项目中 lambda 和容器的代码。其他项目的 logger 返回 `403`。

`POST /v1/ingest/events` 仅供平台服务使用；项目调用会收到 `403`。
