# 删除 Logger

`DELETE /v1/loggers/{id}` 删除一个 manual logger 及其日志和归档。需要 owner 角色。项目 logger 无法删除。

```bash
curl -X DELETE "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

`200 OK`，返回被删除的 logger（字段与[获取 Logger](/zh/docs/logs/v1/api-reference/get-logger/) 相同）。

## 错误

| 状态码 | 何时 |
|--------|------|
| 401 | 没有凭证 |
| 403 | logger 属于其他项目、调用方不是 owner，或者它是项目 logger |
