# OpenAPI 规范

`GET /openapi` 返回根据 Lambda API 的路由生成的 OpenAPI 3.0 文档。它不需要凭证。

## 示例

```bash
curl "https://lambda.hola.cloud/openapi"
```

## 响应

节选：

```json
{
    "openapi": "3.0.0",
    "info": {"version": "1", "title": "Gopress"},
    "servers": [{"url": "https://fincaman.dataless.io"}],
    "paths": {
        "/api/v0/lambdas": {"get": {"operationId": "ListLambdas"}, "post": {"operationId": "CreateLambda"}},
        "/api/v0/lambdas/{lambda_id}": {"get": {"operationId": "GetLambda"}}
    },
    "components": {"schemas": {}}
}
```

该文档是自动生成的，并不完整：其中的 `info` 和 `servers` 是占位值（请使用 `https://lambda.hola.cloud`），也没有描述响应和错误。本参考才是该 API 的权威说明。
