# 流式传输和过滤

读取从内存中最旧的数据开始（参见[存储](/zh/docs/logs/)），到达最新数据时结束。添加 `follow`（一个 flag，无需取值）可保持连接打开，并在新数据到达时接收。

## Manual logger：`/filter`

`GET /v1/loggers/{id}/filter` 返回满足所有 `regex` 参数的已存储行（Go [RE2 语法](https://github.com/google/re2/wiki/Syntax)）。不带 `regex` 时返回全部内容。

```bash
curl -G "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/filter" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-urlencode "regex=error|critical"
```

重复 `regex` 可要求同时满足多个表达式，添加 `follow` 可持续跟踪 logger：

```bash
curl -N "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/filter?regex=error&regex=payment&follow" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 项目 logger：`/events`

项目 logger 存储带元数据的事件。`GET /v1/loggers/{id}/events` 以 `format=ndjson`（默认：每行一个 JSON 对象，包含元数据和 `message`）或 `format=text`（`<recv_ts> <source> <level> <message>`）返回事件。`regex` 匹配消息内容。

`$HOLA_LOGGER_ID` 是项目 logger 的 id：`logger-` 加上去掉 `project-` 前缀的项目 id（在 shell 中：`HOLA_LOGGER_ID=logger-${HOLA_PROJECT_ID#project-}`）。

```bash
curl -N "https://instantlogs.hola.cloud/v1/loggers/$HOLA_LOGGER_ID/events?format=text&regex=timeout&follow" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```
2026-12-20T10:15:02.123456Z lambda error timeout after 10s
```

`/events` 只能读取存储事件的 logger；manual logger 请使用 `/filter`。

## 更早的数据

已移出内存的数据保存在 logger 的归档中：用 `GET /v1/loggers/{id}/archive` 列出，用 `GET /v1/loggers/{id}/archive/{block}` 下载某个块。参见[归档](/zh/docs/logs/v1/api-reference/archive/)。
