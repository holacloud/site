# 创建 Logger API 密钥

> 已弃用：请使用[项目 API 密钥](/zh/docs/platform/identity/)，它适用于项目的所有 logger 和所有服务。

`POST /v1/loggers/{id}/apiKeys` 创建一个只对单个 logger 拥有完全访问权限（读取、摄入和管理）的密钥。需要 owner 角色。

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/apiKeys" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "ci"}'
```

## 响应

`secret` 只返回一次：

```json
{
  "name": "ci",
  "key": "3b9f6c2e-1d4a-4f0b-9c8e-7a6d5e4f3a2b",
  "secret": "9e8d7c6b-5a4f-4e3d-8c2b-1a0f9e8d7c6b",
  "creation_date": "2026-12-20T10:00:00Z"
}
```

像项目密钥一样，通过 `Api-Key` 和 `Api-Secret` 将其发送到该 logger 的端点。

## 错误

| 状态码 | 何时 |
|--------|------|
| 401 | 没有凭证 |
| 403 | logger 属于其他项目，或调用方不是 owner |
