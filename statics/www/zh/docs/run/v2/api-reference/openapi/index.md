# OpenAPI 规范

返回根据 Run 的路由生成的 OpenAPI 3.1 文档。不需要凭证。

## 请求

```http
GET /openapi.json
Host: run.hola.cloud
```

```bash
curl "https://run.hola.cloud/openapi.json"
```

## 响应

```json
{
  "openapi": "3.1.0",
  "info": {
    "title": "HolaRun",
    "version": "1"
  },
  "servers": [
    {"url": "https://run.hola.cloud"},
    {"url": "http://run.hola.cloud"}
  ],
  "paths": {
    "/api/service/images": {
      "get": {"operationId": "ServiceImages", "responses": {}}
    }
  }
}
```

此处的文档已做删减。它列出路径和方法，但不包含请求体和响应体：本参考文档对它们做了说明。
