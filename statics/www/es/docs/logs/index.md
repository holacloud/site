# InstantLogs

InstantLogs proporciona loggers HTTP para ingesta de bytes crudos y streaming/filtrado.

## Autenticación

Las peticiones llegan a través de Glue, que verifica la credencial y reenvía una identidad firmada. Usa una API key del proyecto (`Api-Key`/`Api-Secret`) o una sesión con `X-Project` en cualquier endpoint. Los loggers pertenecen a un proyecto: cualquier identidad del proyecto puede leerlos e ingerir en ellos, y solo los owners del proyecto pueden crear o borrar loggers. Las API keys y los owners de cada logger siguen funcionando pero están obsoletos: usa las API keys del proyecto.

## Logger del proyecto

Cada proyecto tiene un logger por defecto, `logger-project-<project-id>`, que se crea bajo demanda y no se puede borrar. La plataforma envía ahí los logs de las lambdas del proyecto, de sus contenedores de Run y el log de acceso de Glue, con metadatos como `source`, `level` y `request_id`. Consulta [Logs del proyecto](/es/docs/plataforma/logs-del-proyecto/).

```bash
echo "hello" | curl -X POST "https://instantlogs.hola.cloud/v1/ingest" \
  -H "Api-Key: $HOLA_API_KEY" -H "Api-Secret: $HOLA_API_SECRET" --data-binary @-
```

## Resumen de API

| Método | Ruta | Descripción |
|--------|------|-------------|
| GET | `/v1/project/logger` | El logger por defecto del proyecto del llamante, creado si no existe |
| POST | `/v1/ingest` | Añadir al logger del proyecto, un evento por línea (`?source=`, `?level=`) |
| GET | `/v1/loggers` | Los loggers del proyecto, primero el logger del proyecto |
| POST | `/v1/loggers` | Crear un logger manual en el proyecto del llamante |
| GET | `/v1/loggers/{id}` | Obtener detalles del logger, incluidos owners y API keys |
| DELETE | `/v1/loggers/{id}` | Eliminar un logger |
| POST | `/v1/loggers/{id}/ingest` | Ingerir bytes crudos del request, devuelve `{ "n": bytes }` |
| GET | `/v1/loggers/{id}/filter?regex=...` | Transmitir entradas que coinciden con una regex |
| GET | `/v1/loggers/{id}/events` | Transmitir eventos; `follow` se activa por presencia del flag |
| GET | `/v1/loggers/{id}/stats` | Obtener estadísticas de ejecución |
| POST | `/v1/loggers/{id}/apiKeys` | Crear una API key del logger (obsoleto) |
| DELETE | `/v1/loggers/{id}/apiKeys/{apiKey}` | Eliminar una API key del logger (obsoleto) |
| POST | `/v1/ingest/events` | Solo para servicios de la plataforma: eventos logframe enrutados por `metadata.project_id` al logger de cada proyecto, devuelve `events` y `bytes` |
