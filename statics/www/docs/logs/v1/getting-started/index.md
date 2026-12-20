# Getting Started

This guide creates a logger, sends lines to it and filters them, using a project API key.

## 1. Get a project API key

Create one in the console (**project > API keys**) and export it:

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

Your project already has a logger with the logs of its lambdas, containers and requests: see [Project logs](/docs/platform/project-logs/). The steps below create a separate logger for your own logs.

## 2. Create a logger

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "app"}'
```

The response contains the logger `id`. Keep it:

```bash
export LOGGER_ID="logger-5f0c2b9e-8f3a-4c41-9d0e-2a7b6c1d3e4f"
```

## 3. Send lines

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/ingest" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary $'hello\nerror line\n'
```

The response is the number of bytes stored:

```json
{"n":17}
```

## 4. Filter

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/filter?regex=error" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```
error line
```

Add `&follow` to keep the connection open and receive new matching lines as they arrive.

## Next steps

- [Ingesting Logs](/docs/logs/v1/ingesting-logs/)
- [Streaming and Filtering](/docs/logs/v1/streaming-filtering/)
- [API Reference](/docs/logs/v1/api-reference/)
