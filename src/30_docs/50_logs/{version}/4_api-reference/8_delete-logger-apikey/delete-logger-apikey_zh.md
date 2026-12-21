# 删除 Logger API 密钥

> 已弃用：请使用[项目 API 密钥](/zh/docs/platform/identity/)。

`DELETE /v1/loggers/{id}/apiKeys/{apiKey}` 删除一个 logger 级 API 密钥。`{apiKey}` 是密钥对中的 `key`。需要 owner 角色。

```bash
curl -X DELETE "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/apiKeys/3b9f6c2e-1d4a-4f0b-9c8e-7a6d5e4f3a2b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

`204 No Content`，即使该密钥不存在也是如此。

## 错误

| 状态码 | 何时 |
|--------|------|
| 401 | 没有凭证 |
| 403 | logger 属于其他项目，或调用方不是 owner |
