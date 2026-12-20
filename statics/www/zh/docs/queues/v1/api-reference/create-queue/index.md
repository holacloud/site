# 创建队列

`POST /v1/queues` 在调用方的项目中创建一个队列。需要 owner 角色。

## 请求体

| 字段 | 类型 | 描述 |
|-------|------|-------------|
| `name` | string | 队列名称：不能为空，不含 `/`，在项目内唯一 |

```bash
curl -X POST "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "jobs"}'
```

## 响应

`201 Created`，响应体为空。

## 错误

| 状态码 | 何时 |
|--------|------|
| 400 | 名称无效（`invalid_queue_name`）或 JSON 格式错误 |
| 401 | 没有凭证 |
| 403 | 没有项目，或调用方不是 owner |
| 409 | 项目中已存在该队列（`queue_exists`） |
