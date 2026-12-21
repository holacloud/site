# 后端状态

对每个项目第一个 router 的第一个 host 请求 `https://<host>`（超时 3 秒），并返回每个 host 的响应结果。

## 认证

仅限平台管理员：即在 Glue2 管理员配置中列出的用户的控制台会话。不带凭证的请求返回 `401`；API 密钥和非管理员用户返回 `403`。

## 请求

```http
GET /v0/status
Host: glue2.hola.cloud
```

```bash
curl "https://glue2.hola.cloud/v0/status" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## 响应

```json
[
  {
    "id": "project-123",
    "name": "My Project",
    "host": "my-project.hola.cloud",
    "status": 200,
    "statusText": "200 OK"
  },
  {
    "id": "project-456",
    "name": "Another Project",
    "host": "another-project.hola.cloud",
    "error": "Get \"https://another-project.hola.cloud\": context deadline exceeded (Client.Timeout exceeded while awaiting headers)"
  }
]
```

请求失败时，该项包含 `error`，而不是 `status` 和 `statusText`。
