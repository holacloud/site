# Enviando Logs

## A un logger manual

`POST /v1/loggers/{id}/ingest` guarda el cuerpo de la petición tal cual. Las líneas se separan con `\n`; envía tantas como quieras en una petición.

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/ingest" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary @app.log
```

La respuesta es el número de bytes guardados:

```json
{"n":18}
```

Usa `--data-binary` (no `-d`) para que curl conserve los saltos de línea.

## Al logger del proyecto

`POST /v1/ingest` añade datos al logger del proyecto del llamante: cada línea se convierte en un evento, con `?source=` y `?level=` como metadatos, y la plataforma añade `project_id`, `logger_id`, `recv_ts` y `request_id`. Consulta [Logs del proyecto](/es/docs/plataforma/logs-del-proyecto/) para los detalles y el formato enmarcado con tus propios metadatos.

```bash
echo "payment received" | curl -X POST "https://instantlogs.hola.cloud/v1/ingest?source=billing&level=info" \
  -H "Api-Key: $HOLA_API_KEY" -H "Api-Secret: $HOLA_API_SECRET" --data-binary @-
```

Enviar líneas a `POST /v1/loggers/logger-project-<project-id>/ingest` hace lo mismo.

## Quién puede ingerir

Cualquier identidad del proyecto del logger: una API key del proyecto, la sesión de un miembro con `X-Project` o el código de las lambdas y contenedores del proyecto. Los loggers de otros proyectos responden `403`.

`POST /v1/ingest/events` está reservado a los servicios de la plataforma; los proyectos reciben `403`.
