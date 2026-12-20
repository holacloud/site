# 更新用户偏好

`PATCH /v1/config` 将一个 JSON 对象合并到会话用户的偏好中（JSON merge patch）：你发送的键会替换其值，其他键保持不变，`null` 会删除一个键。

## 认证

控制台会话（带或不带 `X-Project` 均可）。API 密钥和 workload 凭证会收到 `403 user_required`。参见[认证](/zh/docs/config/v1/api-reference/)。

## 请求

```bash
curl -X PATCH "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"theme": "dark", "sidebar": {"collapsed": true}}'
```

## 响应

`200`，响应体为空。要删除一个键，将其以 `null` 发送：

```bash
curl -X PATCH "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"sidebar": null}'
```

## 错误

| 状态码 | 描述 |
|--------|-------------|
| 400 | JSON 请求体格式错误 |
| 401 | `unauthenticated`：没有有效凭证 |
| 403 | `user_required`：不是用户会话 |
