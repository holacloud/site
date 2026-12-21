# 写入消息

`POST /v1/queues/{name}:write` 向队列追加消息。请求体是一系列 JSON 值（通常每行一个）；每个值是一条消息。需要 owner 角色。

```bash
curl -X POST "https://queues.hola.cloud/v1/queues/jobs:write" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary $'{"id":1,"task":"resize"}\n{"id":2,"task":"email"}\n'
```

## 响应

`204 No Content`。

一个队列最多容纳 1000 万条待处理消息；队列已满时，写入会等待。

## 错误

| 状态码 | 何时 |
|--------|------|
| 400 | 某个值不是有效的 JSON（它之前的值已经写入） |
| 401 | 没有凭证 |
| 403 | 没有项目，或调用方不是 owner |
| 404 | 项目中没有该名称的队列 |
