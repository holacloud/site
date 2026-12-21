# Streaming y Filtrado

Las lecturas empiezan en los datos más antiguos que hay en memoria (consulta [Almacenamiento](/es/docs/logs/)) y terminan al llegar a los más nuevos. Añade `follow` (un flag, sin valor) para mantener la conexión abierta y recibir los datos nuevos a medida que llegan.

## Loggers manuales: `/filter`

`GET /v1/loggers/{id}/filter` devuelve las líneas guardadas que cumplen todos los parámetros `regex` (sintaxis [RE2](https://github.com/google/re2/wiki/Syntax) de Go). Sin `regex` lo devuelve todo.

```bash
curl -G "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/filter" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-urlencode "regex=error|critical"
```

Repite `regex` para exigir varias expresiones, y añade `follow` para seguir el logger:

```bash
curl -N "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/filter?regex=error&regex=payment&follow" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## El logger del proyecto: `/events`

El logger del proyecto guarda eventos con metadatos. `GET /v1/loggers/{id}/events` los devuelve con `format=ndjson` (por defecto: un objeto JSON por línea, los metadatos más `message`) o `format=text` (`<recv_ts> <source> <level> <message>`). `regex` se aplica al mensaje.

`$HOLA_LOGGER_ID` es el id del logger del proyecto: `logger-` más el id del proyecto sin `project-` (en una shell, `HOLA_LOGGER_ID=logger-${HOLA_PROJECT_ID#project-}`).

```bash
curl -N "https://instantlogs.hola.cloud/v1/loggers/$HOLA_LOGGER_ID/events?format=text&regex=timeout&follow" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```
2026-12-20T10:15:02.123456Z lambda error timeout after 10s
```

`/events` solo lee loggers que guardan eventos; usa `/filter` para los loggers manuales.

## Datos anteriores

Los datos que ya salieron de la memoria están en el archivo del logger: lístalo con `GET /v1/loggers/{id}/archive` y descarga un bloque con `GET /v1/loggers/{id}/archive/{block}`. Consulta [Archivo](/es/docs/logs/v1/api-reference/archive/).
