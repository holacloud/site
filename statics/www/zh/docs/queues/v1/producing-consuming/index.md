# 生产与消费

## 生产

`POST /v1/queues/{name}:write` 接收包含一个或多个 JSON 值（对象、字符串、数字……）的请求体。每个值成为一条消息。请每行写一个紧凑的值，这样读取者每行得到一条消息。

```bash
curl -X POST "https://queues.hola.cloud/v1/queues/jobs:write" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary @messages.ndjson
```

响应为 `204 No Content`。如果某个值不是有效的 JSON，响应为 `400`，而它之前的值已经进入队列。

## 消费

`GET /v1/queues/{name}:read` 从队列中移除消息并按写入顺序逐行发送。每条消息只投递给一个读取者。

```bash
curl -N "https://queues.hola.cloud/v1/queues/jobs:read" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Limit: 10"
```

- `Limit`（是标头，不是查询参数）是要读取的消息数；默认为 1000。
- 读取会等待新消息，直到获得 `Limit` 条，并在读到每条消息后立即发送。在 curl 中使用 `-N` 可以在消息到达时立即看到。
- `Wait`（标头，例如 `20s` 或 `500ms`，最长 5 分钟）是整个读取的最长时间。到期后返回 `200` 以及到那时为止读取的消息，可能一条也没有。`Wait: 0s` 只读取队列中已有的消息。不设置时，读取会一直等待。
- 客户端断开连接后，读取会停止取走消息。即便如此，断开前刚发送的消息仍可能丢失，而且队列存放在内存中：重要工作的状态也请保存在数据库中，并定期检查未完成的工作。
- 在 lambda 中，请使用不超过 5 秒的 `Wait` 并设置 `Limit`：`hola.fetch` 在 10 秒后中断，已收到的消息也会随之丢失。

## 谁可以写入和读取

写入和读取需要项目的 owner 角色（目前每个成员和每个项目 API 密钥都是 owner）。其他项目的队列返回 `404`。
