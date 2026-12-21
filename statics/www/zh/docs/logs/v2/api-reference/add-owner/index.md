# 添加 Logger Owner

> 已弃用：logger 的访问权限按项目判定。请将成员加入项目。

`POST /v1/loggers/{id}/owners` 将一个用户 id 添加到 logger 的 `owners`。owner 只对项目出现之前创建的 logger（没有 `project_id`）授予访问权限；在项目的 logger 中，该列表仅供参考。需要 owner 角色。

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/owners" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"user_id": "user-456"}'
```

## 响应

`204 No Content`，即使该用户已经是 owner 也是如此。

## 错误

| 状态码 | 何时 |
|--------|------|
| 401 | 没有凭证 |
| 403 | logger 属于其他项目，或调用方不是 owner |
