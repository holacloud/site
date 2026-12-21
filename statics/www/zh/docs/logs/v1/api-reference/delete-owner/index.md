# 删除 Logger Owner

> 已弃用：logger 的访问权限按项目判定。

`DELETE /v1/loggers/{id}/owners/{ownerId}` 从 logger 的 `owners` 中移除一个用户 id。需要 owner 角色。用户不能移除自己。

```bash
curl -X DELETE "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/owners/user-456" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

`204 No Content`，即使该用户不是 owner 也是如此。

## 错误

| 状态码 | 何时 |
|--------|------|
| 401 | 没有凭证 |
| 403 | logger 属于其他项目，或调用方不是 owner |
| 500 | 调用方试图移除自己 |
