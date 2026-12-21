# 创建 Config

`POST /v0/configs` 在调用方的项目中创建配置。请求体为 `{"entries": {...}}`；每个条目包含 `value`（字符串）、`description` 和 `isSecret`。`id` 和 `project_id` 由服务设置。

## 认证

项目的 owner：项目 API 密钥、带 `X-Project` 的会话或 workload 凭证。参见[认证](/zh/docs/config/v1/api-reference/)。

## 请求

```bash
curl -X POST "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"entries": {"database.host": {"value": "db.example.com", "description": "Primary database"}, "feature.newCheckout": {"value": "true", "description": "Enable the new checkout"}}}'
```

## 响应

`201 Created`：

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
| 400 | JSON 请求体格式错误 |
| 401 | `unauthenticated`：没有有效凭证 |
| 403 | `project_required`：凭证没有项目 |
| 403 | `forbidden`：不是项目的 owner |
| 500 | 请求体与类型不匹配（例如 `value` 不是字符串，或请求体为空） |
