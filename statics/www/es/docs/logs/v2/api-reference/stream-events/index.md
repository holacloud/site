# Transmitir Eventos

`GET /v1/loggers/{id}/events` devuelve los eventos de un logger que guarda eventos, como el [logger del proyecto](/es/docs/plataforma/logs-del-proyecto/). Para los loggers manuales usa [Filtrar Logs](/es/docs/logs/v1/api-reference/filter-logs/).

## Parámetros de consulta

| Parámetro | Descripción |
|-----------|-------------|
| `format` | `ndjson` (por defecto) o `text` |
| `regex` | Expresión regular de Go (RE2) sobre el mensaje. Repítelo para exigir varias |
| `follow` | Flag: mantiene la conexión abierta y envía los eventos nuevos |

`$HOLA_LOGGER_ID` es el id del logger del proyecto: `logger-` más el id del proyecto sin `project-` (en una shell, `HOLA_LOGGER_ID=logger-${HOLA_PROJECT_ID#project-}`).

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$HOLA_LOGGER_ID/events?format=ndjson" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

Con `ndjson` (`application/x-ndjson`), un objeto por evento: sus metadatos más `message`.

```
{"level":"info","logger_id":"logger-123","message":"payment received","project_id":"project-123","recv_ts":"2026-12-20T10:15:02.123456Z","request_id":"9f1c2d3e","source":"billing"}
```

Con `text`, una línea por evento: `<recv_ts> <source> <level> <message>`.

```
2026-12-20T10:15:02.123456Z billing info payment received
```

## Errores

| Estado | Cuándo |
|--------|--------|
| 400 | `regex` no válido o `format` no soportado |
| 401 | Sin credenciales |
| 403 | El logger pertenece a otro proyecto, o está bloqueado |
