# 入门

本指南使用项目 API 密钥创建一个队列，写入消息并读取它们。在控制台中创建密钥（**project > API keys**）并导出：

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

## 1. 创建队列

```bash
curl -X POST "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "jobs"}'
```

响应为 `201 Created`，响应体为空。

## 2. 写入消息

请求体是一系列 JSON 值，每行一个：

```bash
curl -X POST "https://queues.hola.cloud/v1/queues/jobs:write" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary $'{"id":1,"task":"resize"}\n{"id":2,"task":"email"}\n'
```

响应为 `204 No Content`。

## 3. 读取消息

读取会从队列中移除消息。`Limit` 标头指定读取的数量：

```bash
curl "https://queues.hola.cloud/v1/queues/jobs:read" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Limit: 2"
```

```
{"id":1,"task":"resize"}
{"id":2,"task":"email"}
```

读取会一直等待，直到获得 `Limit` 条消息（默认 1000），因此请始终设置它。

## 后续步骤

- [管理队列](/zh/docs/queues/v1/managing-queues/)
- [生产与消费](/zh/docs/queues/v1/producing-consuming/)
- [API 参考](/zh/docs/queues/v1/api-reference/)
