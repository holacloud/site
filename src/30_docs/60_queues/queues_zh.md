# 队列

队列（Tailon 服务）是简单的内存消息队列，服务地址为 `https://queues.hola.cloud`。生产者向队列写入 JSON 消息，消费者按顺序读取；每条消息只投递给一个读取者。

## 项目

队列属于调用方的项目。每个项目都有自己的命名空间，因此两个项目可以各自拥有一个 `jobs` 队列，而其他项目的队列会返回 `404`。你始终只使用队列的名称本身。

## 认证

使用项目 API 密钥（`Api-Key` 和 `Api-Secret` 标头）、带有 `X-Project` 的控制台会话，或你的 lambda 和容器的 workload 凭证。列出和查看队列只需要项目的身份；创建、删除、写入和读取（读取会消费消息）需要 owner 角色（目前每个成员和每个项目 API 密钥都是 owner）。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

```bash
curl "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 限制

- 队列和消息保存在内存中：服务重启后会丢失。
- 一个队列最多容纳 1000 万条待处理消息；队列已满时，写入会等待。
- 删除队列尚未实现。

## API 概览

| 方法 | 路径 | 描述 |
|--------|------|-------------|
| POST | `/v1/queues` | 创建队列 |
| GET | `/v1/queues` | 列出项目的队列名称 |
| GET | `/v1/queues/{name}` | 队列长度和计数器 |
| DELETE | `/v1/queues/{name}` | 未实现：队列不会被删除 |
| POST | `/v1/queues/{name}:write` | 写入 JSON 消息 |
| GET | `/v1/queues/{name}:read` | 以 NDJSON 读取（并移除）消息 |
| GET | `/v1/clients` | 当前连接的读取者和写入者 |
| GET | `/me` | 服务看到的身份 |

参见 [API 参考](/zh/docs/queues/v1/api-reference/)。
