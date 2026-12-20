# 归档

当一个 1 MiB 的块写满时，InstantLogs 会将其压缩并保存到磁盘。每个 logger 最多保留 `archive_limit` 字节（默认 1 GiB）；超出后删除最旧的块。logger 所属项目的任何身份都可以读取归档。

## 列出归档块

`GET /v1/loggers/{id}/archive`

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/archive" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{
  "bytes": 312480,
  "limit": 1073741824,
  "blocks": [
    {
      "name": "2026-12-20-10-59-21-000.log.gz",
      "size": 312480,
      "date": "2026-12-20T10:59:21Z"
    }
  ]
}
```

块以完成时刻（UTC）命名，因此按名称排序即为时间顺序。

## 下载块

`GET /v1/loggers/{id}/archive/{block}` 以 `application/gzip` 返回该块。其内容就是 logger 存储的数据：manual logger 为原始行，项目 logger 为分帧事件。

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/archive/2026-12-20-10-59-21-000.log.gz" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  | gunzip
```

未知的块返回 `404`。
