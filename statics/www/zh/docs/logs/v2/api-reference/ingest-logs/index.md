# 摄入日志

`POST /v1/loggers/{id}/ingest` 将请求体追加到 logger。logger 所属项目的任何身份都可以使用。

- **Manual logger** 按原样存储请求体，各行以 `\n` 分隔。
- **项目 logger** 将每一行转换为一个事件（`?source=` 和 `?level=` 设置其元数据）。[`POST /v1/ingest`](/zh/docs/platform/project-logs/) 无需 logger id 即可完成同样的操作。

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/ingest" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary $'line one\nline two\n'
```

## 响应

`200 OK`，返回已存储的字节数：

```json
{"n":18}
```

项目 logger 还会返回事件数（`events`）。

## 错误

| 状态码 | 何时 |
|--------|------|
| 401 | 没有凭证 |
| 403 | logger 属于其他项目，或已被封禁 |
