# InstantLogs

InstantLogs 将日志保存在内存中，因此可以在日志到达时通过 HTTP 实时跟踪和过滤，并把较旧的数据归档到磁盘。服务地址为 `https://instantlogs.hola.cloud`。

每个 logger 都属于一个项目。共有两种：

| 类型 | Id | 存储内容 | 读取方式 |
|------|----|----------|----------|
| `project` | `logger-<uuid>`（项目 `project-<uuid>`）| 带元数据的事件：你的 lambda、容器和 Glue 请求的日志，以及你发送到 `POST /v1/ingest` 的内容 | `GET /v1/loggers/{id}/events` |
| `manual` | `logger-<uuid>` | 原始行，与发送时完全一致 | `GET /v1/loggers/{id}/filter` |

每个项目都有自己的项目 logger，首次使用时创建，无法删除：参见[项目日志](/zh/docs/platform/project-logs/)。如需把其他日志分开存放，可创建 manual logger。

## 认证

使用项目 API 密钥（`Api-Key` 和 `Api-Secret` 标头），或带有 `X-Project` 的控制台会话。项目的任何身份都可以读取其 logger 并向其摄入数据；创建和删除 logger 需要 owner 角色（目前每个成员和每个项目 API 密钥都是 owner）。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

```bash
curl "https://instantlogs.hola.cloud/v1/loggers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 存储

logger 将最近的数据保存在内存中，共 10 个 1 MiB 的块。块写满后会被压缩并归档到磁盘，最旧的块随之移出内存。每个 logger 最多保留 1 GiB 归档（`archive_limit`），超出后删除最旧的归档块。读取（`/filter`、`/events`）覆盖内存中的数据；更早的数据在[归档](/zh/docs/logs/v1/api-reference/archive/)中。

## API 概览

| 方法 | 路径 | 描述 |
|--------|------|-------------|
| GET | `/v1/project/logger` | 调用方的项目 logger，不存在时创建 |
| POST | `/v1/ingest` | 向项目 logger 追加事件 |
| GET | `/v1/loggers` | 项目的 logger，项目 logger 排在最前 |
| POST | `/v1/loggers` | 创建 manual logger |
| GET | `/v1/loggers/{id}` | 获取 logger 及其用量 |
| DELETE | `/v1/loggers/{id}` | 删除 manual logger |
| POST | `/v1/loggers/{id}/ingest` | 向 logger 追加数据 |
| GET | `/v1/loggers/{id}/filter` | 匹配 `regex` 的行，可选择持续跟随新行 |
| GET | `/v1/loggers/{id}/events` | NDJSON 或文本格式的事件，可选择持续跟随新事件 |
| GET | `/v1/loggers/{id}/stats` | 运行时统计 |
| GET | `/v1/loggers/{id}/archive` | 归档块 |
| GET | `/v1/loggers/{id}/archive/{block}` | 下载归档块（gzip） |

每个 logger 单独的 API 密钥和 owner（`/v1/loggers/{id}/apiKeys`、`/v1/loggers/{id}/owners`）仍然可用，但已弃用：请使用项目 API 密钥。参见 [API 参考](/zh/docs/logs/v1/api-reference/)。
