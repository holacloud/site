# 获取用户偏好

`GET /v1/config` 返回会话用户的偏好对象，尚未存储任何内容时返回 `{}`。在每个项目中都是同一个对象。

## 认证

控制台会话（带或不带 `X-Project` 均可）。API 密钥和 workload 凭证会收到 `403 user_required`。参见[认证](/zh/docs/config/v1/api-reference/)。

## 请求

```bash
curl "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## 响应

```json
{
  "sidebar": {"collapsed": true},
  "theme": "dark"
}
```

## 错误

| 状态码 | 描述 |
|--------|-------------|
| 401 | `unauthenticated`：没有有效凭证 |
| 403 | `user_required`：不是用户会话 |
