# 项目日志

每个项目在 InstantLogs 中都有一个 logger：项目 `project-<uuid>` 对应 `logger-<uuid>`（即去掉 `project-` 前缀的项目 id）。平台会将你的 lambda、容器以及 Glue 为你的项目处理的请求的日志写入其中，因此在一个地方就能看到某个请求中发生的所有事情。

项目 logger 在首次使用时创建，且无法删除。项目的任何身份都可以读取和写入它。旧 id `logger-project-<project-id>` 仍可作为别名使用。

## 记录的内容

每个事件都包含消息和元数据。所有事件都有 `project_id`、`source`、`level`，如果存在的话还有 `request_id`。

| `source` | 内容 | 元数据 |
|---|---|---|
| `lambda` | 每次调用中的 `console.log/info/warn/error/debug`、未捕获的异常（附带其 JavaScript 堆栈）、超时和编译错误 | `resource_id`（lambda id）、`request_id`、`level`（`debug`、`info`、`warn`、`error`）、`type`（`console`、`exception`、`limit`） |
| `run` | 每个容器的 stdout 和 stderr | `resource_id`（deployment id）、`service`、`container`、`stream`、`level`（stdout 为 `info`，stderr 为 `error`，或该行自带的级别，见下文）、`type: container` |
| `glue` | 每个发往项目 host 的请求，以及项目使用其凭证对平台服务发起的每次调用，各记录一行访问日志，例如 `GET app.example.com /api 200 512B 3ms` | `host`、`method`、`path`、`status`、`bytes`、`duration_ms`、`remote`、`user_agent`、`request_id`、`route_project`（拥有该 host 的项目）、`level`（5xx 为 `error`，4xx 为 `warn`）、`type: access` |

Glue 访问日志中的 `request_id` 与处理该请求的 lambda 日志中的相同。在 lambda 中，`requestId()`（或 `header("X-Request-Id")`）会返回它。

如果容器输出的一行是带有文本字段 `level`（`debug`、`info`、`warn`、`error`……）的 JSON 对象，则使用该级别。在 Go 中，`log` 写入 stderr，所有内容都会显示为 `error`；请使用 `slog.New(slog.NewJSONHandler(os.Stderr, nil))`。

限制：

- Lambda：超过 16 KiB 的消息会被截断，每次调用最多记录 200 行 console 输出（最后一行会说明丢弃了多少行）。
- 容器：超过 16 KiB 的行会被截断（`truncated: true`）。
- 日志记录永远不会拖慢你的代码：平台会缓冲事件，缓冲区满时会丢弃事件。
- 在项目功能出现之前创建的 lambda 和服务不会发送日志。

## 读取日志

使用 [hola CLI](/zh/docs/cli/commands/)：

```bash
hola logs -f                    # 持续跟踪项目日志
hola logs --source lambda --tail 50
hola logs --request-id <id>     # 某个请求的全部内容
```

使用 API，配合项目 API 密钥：

`$HOLA_LOGGER_ID` 是项目 logger 的 id：`logger-` 加上去掉 `project-` 前缀的项目 id（在 shell 中：`HOLA_LOGGER_ID=logger-${HOLA_PROJECT_ID#project-}`）。

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$HOLA_LOGGER_ID/events?format=ndjson" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

`format` 可以是 `ndjson`（每行一个 JSON 事件）或 `text`；添加 `follow` 可保持连接打开并接收新事件，添加 `regex=` 可过滤事件。

## 写入你自己的事件

`POST /v1/ingest` 会追加到调用方的项目 logger。请求体每行一个事件；`?source=` 和 `?level=` 用于设置其元数据。`project_id` 始终是调用方的项目。

```bash
echo "payment received" | curl -X POST "https://instantlogs.hola.cloud/v1/ingest?source=billing&level=info" \
  -H "Api-Key: $HOLA_API_KEY" -H "Api-Secret: $HOLA_API_SECRET" --data-binary @-
```

它也接受带有元数据的 framed 事件（`Content-Type: application/x-holacloud-logframe-v1`），这是平台服务所使用的格式。

## 端点

| 端点 | |
|---|---|
| `GET /v1/project/logger` | 调用方的项目 logger，不存在时自动创建 |
| `POST /v1/ingest` | 向项目 logger 追加事件 |
| `GET /v1/loggers` | 项目的 logger 列表，项目 logger 排在首位 |
| `POST /v1/loggers` | 在项目中创建另一个（手动）logger |
| `GET /v1/loggers/{id}/events?format=ndjson\|text&follow&regex=` | 读取事件 |
| `GET /v1/loggers/{id}/filter`, `/stats` | 过滤行、统计信息 |

每个 logger 单独的 API 密钥和 owner（`/v1/loggers/{id}/apiKeys`、`/owners`）仍然可用，但已被弃用：请使用项目 API 密钥。API 的其余部分请参阅 [InstantLogs 文档](/zh/docs/logs/)。
