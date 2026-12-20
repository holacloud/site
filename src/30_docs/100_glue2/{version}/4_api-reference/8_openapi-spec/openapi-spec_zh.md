# OpenAPI 规范

返回根据 Glue2 API 的路由生成的 OpenAPI 3.1 文档。不需要凭证。

## 请求

```http
GET /openapi.json
Host: glue2.hola.cloud
```

```bash
curl "https://glue2.hola.cloud/openapi.json"
```

## 响应

```json
{
  "openapi": "3.1.0",
  "info": {
    "title": "HolaCloud - Glue2",
    "description": "The software that keeps all HolaCloud services together.",
    "version": "v2.3.1"
  },
  "servers": [
    {"url": "https://glue2.hola.cloud"},
    {"url": "http://glue2.hola.cloud"}
  ],
  "paths": {}
}
```

此处的文档已做删减：`paths` 列出 [API 参考](/zh/docs/glue2/v1/api-reference/)中的路由，不包含请求体和响应体。
