# 获取当前身份

`GET /me` 返回调用方经 Glue 验证后的身份。

## 示例

```bash
curl "https://lambda.hola.cloud/me" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "X-Project: project-123"
```

## 响应

对于带 `X-Project: project-123` 的用户会话：

```json
{
  "id": "user-123",
  "nick": "ana",
  "picture": "https://example.com/ana.png",
  "email": "ana@example.com",
  "kind": "user",
  "project_id": "project-123"
}
```

| 字段 | 说明 |
|-------|-------------|
| `id` | 用户 id；对于 API 密钥或 workload，为其 subject（`apikey:<id>`、`workload:lambda:<id>`） |
| `nick`、`picture`、`email` | 用户的个人资料；API 密钥和 workload 为空 |
| `kind` | `user`、`apikey`、`workload` 或 `service` |
| `project_id` | 请求所操作的项目（不带 `X-Project` 的会话为空） |

## 错误

| 状态 | 原因 |
|--------|-------|
| 401 | 没有凭证（响应体为空） |
