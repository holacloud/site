# 管理队列

## 创建

使用 `name` 调用 `POST /v1/queues`。名称不能为空，也不能包含 `/`，并且在项目内唯一（否则返回 `409 queue_exists`）。其他项目可以使用相同的名称。

```bash
curl -X POST "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "jobs"}'
```

## 列出

`GET /v1/queues` 返回项目中队列的名称：

```bash
curl "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
["jobs", "emails"]
```

## 查看

`GET /v1/queues/{name}` 返回待处理的消息数（`len`），以及自服务启动以来写入和读取的消息数：

```bash
curl "https://queues.hola.cloud/v1/queues/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"len":3,"name":"jobs","reads":10,"writes":13}
```

`GET /v1/clients` 列出当前连接的读取者和写入者。参见[列出客户端](/zh/docs/queues/v1/api-reference/list-clients/)。

## 删除

删除尚未实现：`DELETE /v1/queues/{name}` 返回 `200`，但队列仍然存在。服务重启时队列才会消失。
