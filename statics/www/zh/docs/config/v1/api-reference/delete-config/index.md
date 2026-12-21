# 删除配置

`DELETE /v0/configs/{config_id}` 删除调用方项目中的配置。

## 认证

项目的 owner：项目 API 密钥、带 `X-Project` 的会话或 workload 凭证。参见[认证](/zh/docs/config/v1/api-reference/)。

## 请求

```bash
curl -X DELETE "https://config.hola.cloud/v0/configs/3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

`200`，内容是被删除的配置：

```json
{
  "id": "3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c",
  "project_id": "project-123",
  "entries": {
    "database.host": {"description": "Primary database", "value": "db.example.com", "isSecret": false},
    "feature.newCheckout": {"description": "Enable the new checkout", "value": "true", "isSecret": false}
  }
}
```

## 错误

| 状态码 | 描述 |
|--------|-------------|
| 401 | `unauthenticated`：没有有效凭证 |
| 403 | `project_required`：凭证没有项目 |
| 403 | `forbidden`：不是项目的 owner |
| 404 | `NotFound`：配置不存在或属于其他项目 |
