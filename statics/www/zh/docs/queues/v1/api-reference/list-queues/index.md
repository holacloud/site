# 列出队列

`GET /v1/queues` 返回调用方项目中队列的名称，不保证顺序。

```bash
curl "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

```json
["jobs", "emails"]
```

没有队列的项目会得到 `[]`。
