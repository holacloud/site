# 列出 Buckets

`GET /v1/buckets` 返回调用方项目的 bucket。`created_h` 是以日期表示的 `created_timestamp`。

## 认证

项目的任何身份。参见[认证](/zh/docs/files/v1/api-reference/)。

## 请求

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

```json
[
  {
    "created_h": "2026-06-21T12:40:00Z",
    "created_timestamp": 1782045600000000000,
    "description": "Static assets of my app",
    "id": "bucket-550e8400-e29b-41d4-a716-446655440000",
    "name": "assets",
    "owners": ["user-123"],
    "project_id": "project-123"
  }
]
```

## 错误

| 状态码 | 描述 |
|--------|-------------|
| 401 | `unauthenticated`：没有有效凭证 |
| 403 | `project_required`：凭证没有项目 |
| 500 | 存储错误 |
