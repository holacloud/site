# 列出正在进行的调用

`GET /ongoing` 返回项目中此刻正在运行的 lambda 调用，以调用 id 为键。永远不包含 lambda 的代码。

项目的任何身份都可以调用它。参见[认证](../)。

## 示例

```bash
curl "https://lambda.hola.cloud/ongoing" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

```json
{
  "3c4d5e6f-7a8b-4c9d-8e0f-1a2b3c4d5e6f": {
    "Lambda": {
      "id": "6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b",
      "name": "hello",
      "project_id": "project-123",
      "method": "GET",
      "path": "/api/hello"
    },
    "Timestamp": "2026-12-20T10:30:00.123456789Z"
  }
}
```

没有正在运行的调用时返回 `{}`。`Timestamp` 是调用开始的时间。

## 错误

| 状态 | Code | 原因 |
|--------|------|-------|
| 401 | `unauthenticated` | 没有凭证 |
