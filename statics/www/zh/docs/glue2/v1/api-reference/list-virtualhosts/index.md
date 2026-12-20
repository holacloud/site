# 列出虚拟主机

返回网关当前路由的 host：所有项目的 host（子域名和已验证的自定义域名）。

## 认证

仅限平台管理员：即在 Glue2 管理员配置中列出的用户的控制台会话。不带凭证的请求返回 `401`；API 密钥和非管理员用户返回 `403`。

## 请求

```http
GET /v0/virtualhosts
Host: glue2.hola.cloud
```

```bash
curl "https://glue2.hola.cloud/v0/virtualhosts" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## 响应

```json
["my-project.hola.cloud", "www.example.com"]
```
