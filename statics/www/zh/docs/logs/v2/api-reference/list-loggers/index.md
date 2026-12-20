# 列出 Logger

`GET /v1/loggers` 返回调用方项目的 logger：项目 logger 排在最前（不存在时会创建），其余按名称排序。

```bash
curl "https://instantlogs.hola.cloud/v1/loggers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

logger 数组，字段与[获取 Logger](/zh/docs/logs/v1/api-reference/get-logger/) 相同：

```json
[
  {
    "id": "logger-project-project-123",
    "name": "Project logs: project-123",
    "kind": "project",
    "project_id": "project-123",
    "...": "..."
  },
  {
    "id": "logger-5f0c2b9e-8f3a-4c41-9d0e-2a7b6c1d3e4f",
    "name": "app",
    "kind": "manual",
    "project_id": "project-123",
    "...": "..."
  }
]
```

不带 `X-Project` 的会话会得到该用户作为 owner、在项目出现之前创建的 logger。
