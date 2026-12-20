# 列出客户端

`GET /v1/clients` 返回调用方项目中当前已连接的读取者和写入者，以连接 id 为键。客户端在其 `:read` 或 `:write` 请求保持打开期间存在。

```bash
curl "https://queues.hola.cloud/v1/clients" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

```json
{
  "0d8f3c1e-5b2a-4c7d-9e6f-1a2b3c4d5e6f": {
    "id": "0d8f3c1e-5b2a-4c7d-9e6f-1a2b3c4d5e6f",
    "queue": "jobs",
    "start": "2026-12-20T10:00:00Z",
    "IP": "10.0.0.5:51234",
    "reads": 12,
    "writes": 0
  }
}
```

| 字段 | 描述 |
|-------|-------------|
| `queue` | 它读取或写入的队列 |
| `start` | 请求开始的时间 |
| `IP` | 服务所看到的连接远端地址 |
| `reads`、`writes` | 该请求到目前为止读取或写入的消息数 |
