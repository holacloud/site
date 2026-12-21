# Primeros Pasos

Esta guía crea un logger, le envía líneas y las filtra, usando una API key del proyecto.

## 1. Consigue una API key del proyecto

Crea una en la consola (**proyecto > API keys**) y expórtala:

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

Tu proyecto ya tiene un logger con los logs de sus lambdas, contenedores y peticiones: consulta [Logs del proyecto](/es/docs/plataforma/logs-del-proyecto/). Los pasos siguientes crean un logger aparte para tus propios logs.

## 2. Crea un logger

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "app"}'
```

La respuesta contiene el `id` del logger. Guárdalo:

```bash
export LOGGER_ID="logger-5f0c2b9e-8f3a-4c41-9d0e-2a7b6c1d3e4f"
```

## 3. Envía líneas

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/ingest" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary $'hello\nerror line\n'
```

La respuesta es el número de bytes guardados:

```json
{"n":17}
```

## 4. Filtra

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/filter?regex=error" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```
error line
```

Añade `&follow` para mantener la conexión abierta y recibir las nuevas líneas que coincidan a medida que llegan.

## Siguientes pasos

- [Enviando Logs](/es/docs/logs/v1/enviando-logs/)
- [Streaming y Filtrado](/es/docs/logs/v1/streaming-y-filtrado/)
- [Referencia de la API](/es/docs/logs/v1/api-reference/)
