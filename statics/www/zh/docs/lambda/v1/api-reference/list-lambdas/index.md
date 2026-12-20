# 列出 Lambda

`GET /api/v0/lambdas` 列出调用方项目的 lambda，不含其代码。没有分页。

不带 `X-Project` 的会话会得到调用方在项目功能出现之前创建的 lambda（已弃用）。参见[认证](../)。

## 示例

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

```json
[
  {"id": "6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b", "name": "hello", "method": "GET", "path": "/api/hello"},
  {"id": "0d9e8f7a-6b5c-4d3e-2f1a-0b9c8d7e6f5a", "name": "calc", "method": "POST", "path": "/api/calc"}
]
```

代码和其他字段请使用[获取 Lambda](../get-lambda/)。

## 错误

| 状态 | Code | 原因 |
|--------|------|-------|
| 401 | `unauthenticated` | 没有凭证 |
| 403 | `project_required` | 没有项目的 API 密钥或 workload |
