# 身份公钥

返回用于验证 Glue2 所签发 `X-Hola-Identity` 令牌的 Ed25519 公钥。服务会下载这些公钥来检查每个请求的身份；你自己的容器也可以使用它们。不需要凭证。

## 请求

```http
GET /.well-known/hola-identity-keys
Host: glue2.hola.cloud
```

```bash
curl "https://glue2.hola.cloud/.well-known/hola-identity-keys"
```

## 响应

```json
{
  "keys": [
    {
      "kid": "k20260315-3f9a1c7e2b4d",
      "alg": "Ed25519",
      "public_key": "k20260315-3f9a1c7e2b4d:GwlnUT+l/u8Ptr2amhiqKzwhcmcwnHSL0Vj/eDv+5Bo="
    }
  ]
}
```

`public_key` 的格式为 `<kid>:<32 字节密钥的 base64>`；令牌中的 `kid` 表示由哪个密钥签名。轮换密钥期间可以同时发布多个密钥。响应可以缓存 5 分钟（`Cache-Control: public, max-age=300`）。令牌的内容参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。
