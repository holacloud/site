# 读取消息

`GET /v1/queues/{name}:read` 从队列中移除消息并按写入顺序逐行返回。每条消息只投递给一个读取者。由于读取会消费消息，因此需要 owner 角色。

## 标头

| 标头 | 描述 |
|--------|-------------|
| `Limit` | 要读取的消息数。默认 `1000` |
| `Wait` | 整个读取的最长时间，例如 `20s`。最长 5 分钟。默认无限制 |

```bash
curl -N "https://queues.hola.cloud/v1/queues/jobs:read" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Limit: 2"
```

## 响应

`200 OK`。每条消息在读到后立即发送，后跟一个换行符：

```
{"id":1,"task":"resize"}
{"id":2,"task":"email"}
```

请求会等待新消息，直到读满 `Limit` 条、`Wait` 到期（仍返回 `200`，可能没有消息）或客户端断开连接。

## 错误

| 状态码 | 何时 |
|--------|------|
| 400 `invalid_wait` | `Wait` 不是类似 `20s` 的时长 |
| 401 | 没有凭证 |
| 403 | 没有项目，或调用方不是 owner |
| 404 | 项目中没有该名称的队列 |
