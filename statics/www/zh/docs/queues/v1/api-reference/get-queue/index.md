# 获取队列

`GET /v1/queues/{name}` 返回调用方项目中的一个队列。

```bash
curl "https://queues.hola.cloud/v1/queues/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

```json
{"len":3,"name":"jobs","reads":10,"writes":13}
```

| 字段 | 描述 |
|-------|-------------|
| `name` | 队列名称 |
| `len` | 等待读取的消息数 |
| `writes` | 自服务启动以来写入的消息数 |
| `reads` | 自服务启动以来读取的消息数 |

## 错误

| 状态码 | 何时 |
|--------|------|
| 401 | 没有凭证 |
| 403 | 没有项目 |
| 404 | 项目中没有该名称的队列 |
