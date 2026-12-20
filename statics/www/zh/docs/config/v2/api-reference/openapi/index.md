# OpenAPI 规范

`GET /openapi.json` 返回服务的 OpenAPI 规范，由其路由生成。

## 认证

无。

## 请求

```bash
curl "https://config.hola.cloud/openapi.json"
```

## 响应

`200`，内容为 JSON 格式的规范。
