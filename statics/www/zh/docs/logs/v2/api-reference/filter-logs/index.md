# 过滤日志

`GET /v1/loggers/{id}/filter` 以纯文本返回满足所有 `regex` 参数的已存储行。适用于 manual logger；项目 logger 请使用[流式传输事件](/zh/docs/logs/v1/api-reference/stream-events/)。

## 查询参数

| 参数 | 描述 |
|-----------|-------------|
| `regex` | Go（RE2）正则表达式。重复该参数可要求同时满足多个。不带时返回所有行 |
| `follow` | Flag：保持连接打开并发送新的匹配行 |

```bash
curl -G "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/filter" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-urlencode "regex=error|critical"
```

## 响应

`200 OK`，返回匹配的行：

```
error line
critical: disk full
```

无效的表达式会返回空响应体。
