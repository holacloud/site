# OpenAPI 文档

`GET /openapi.json`

返回根据服务路由生成的 OpenAPI 3.1 文档。它是公开的：不需要凭证。

## 示例

```bash
curl "https://scheduler.hola.cloud/openapi.json"
```

响应 `200 OK`：一个 JSON 文档，包含 `"openapi": "3.1.0"`、`servers`（你调用的 host，`https://` 和 `http://`）以及 `paths`（每个路由和方法）。其中没有描述请求体和响应体：请使用本参考了解它们。`info` 块（`"title": "InceptionGPT"`）是代码模板遗留下来的内容，并不描述 Scheduler。
