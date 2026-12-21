# Ingerir Logs

`POST /v1/loggers/{id}/ingest` añade el cuerpo de la petición a un logger. Cualquier identidad del proyecto del logger puede usarlo.

- **Los loggers manuales** guardan el cuerpo tal cual, con las líneas separadas por `\n`.
- **El logger del proyecto** convierte cada línea en un evento (`?source=` y `?level=` fijan sus metadatos). [`POST /v1/ingest`](/es/docs/plataforma/logs-del-proyecto/) hace lo mismo sin el id del logger.

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/ingest" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary $'line one\nline two\n'
```

## Respuesta

`200 OK` con los bytes guardados:

```json
{"n":18}
```

El logger del proyecto también devuelve el número de eventos (`events`).

## Errores

| Estado | Cuándo |
|--------|--------|
| 401 | Sin credenciales |
| 403 | El logger pertenece a otro proyecto, o está bloqueado |
