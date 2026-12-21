# 删除队列

`DELETE /v1/queues/{name}` 尚未实现：它需要 owner 角色，并返回 `200` 和字符串 `"delete queue"`，但队列及其消息仍然存在。服务重启时队列才会消失。

```bash
curl -X DELETE "https://queues.hola.cloud/v1/queues/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
"delete queue"
```
