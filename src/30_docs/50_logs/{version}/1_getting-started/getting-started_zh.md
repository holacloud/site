# 入门

本指南使用项目 API 密钥创建一个 logger，向其发送日志行并进行过滤。

## 1. 获取项目 API 密钥

在控制台中创建（**project > API keys**）并导出：

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

你的项目已经有一个 logger，其中包含项目的 lambda、容器和请求的日志：参见[项目日志](/zh/docs/platform/project-logs/)。下面的步骤会为你自己的日志另建一个 logger。

## 2. 创建 logger

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "app"}'
```

响应中包含 logger 的 `id`。保存它：

```bash
export LOGGER_ID="logger-5f0c2b9e-8f3a-4c41-9d0e-2a7b6c1d3e4f"
```

## 3. 发送日志行

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/ingest" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary $'hello\nerror line\n'
```

响应为已存储的字节数：

```json
{"n":17}
```

## 4. 过滤

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/filter?regex=error" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```
error line
```

添加 `&follow` 可保持连接打开，并在新的匹配行到达时接收它们。

## 后续步骤

- [摄入日志](/zh/docs/logs/v1/ingesting-logs/)
- [流式传输和过滤](/zh/docs/logs/v1/streaming-filtering/)
- [API 参考](/zh/docs/logs/v1/api-reference/)
