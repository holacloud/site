# InstantLogs

InstantLogs guarda los logs en memoria, así que se pueden seguir y filtrar por HTTP a medida que llegan, y archiva en disco los datos más antiguos. Se sirve en `https://instantlogs.hola.cloud`.

Cada logger pertenece a un proyecto. Hay dos tipos:

| Tipo | Id | Qué guarda | Se lee con |
|------|----|------------|------------|
| `project` | `logger-<uuid>` (proyecto `project-<uuid>`) | Eventos con metadatos: los logs de tus lambdas, contenedores y peticiones de Glue, y lo que envíes a `POST /v1/ingest` | `GET /v1/loggers/{id}/events` |
| `manual` | `logger-<uuid>` | Líneas en crudo, tal como las envías | `GET /v1/loggers/{id}/filter` |

Cada proyecto tiene su logger del proyecto, que se crea la primera vez que se usa y no se puede borrar: consulta [Logs del proyecto](/es/docs/plataforma/logs-del-proyecto/). Crea loggers manuales para separar otros logs.

## Autenticación

Usa una API key del proyecto (cabeceras `Api-Key` y `Api-Secret`) o una sesión de la consola con `X-Project`. Cualquier identidad del proyecto puede leer sus loggers e ingerir en ellos; crear y borrar loggers requiere el rol owner (hoy todos los miembros y todas las API keys del proyecto). Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

```bash
curl "https://instantlogs.hola.cloud/v1/loggers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Almacenamiento

Un logger guarda sus datos más recientes en memoria, en 10 bloques de 1 MiB. Cuando un bloque se llena, se comprime y se archiva en disco, y el bloque más antiguo sale de la memoria. Cada logger guarda hasta 1 GiB de archivo (`archive_limit`); a partir de ahí se borran los bloques archivados más antiguos. Las lecturas (`/filter`, `/events`) cubren los datos en memoria; los anteriores están en el [archivo](/es/docs/logs/v1/api-reference/archive/).

## Resumen de la API

| Método | Ruta | Descripción |
|--------|------|-------------|
| GET | `/v1/project/logger` | El logger del proyecto del llamante, creado si no existe |
| POST | `/v1/ingest` | Añade eventos al logger del proyecto |
| GET | `/v1/loggers` | Los loggers del proyecto, primero el logger del proyecto |
| POST | `/v1/loggers` | Crea un logger manual |
| GET | `/v1/loggers/{id}` | Un logger, con su uso |
| DELETE | `/v1/loggers/{id}` | Borra un logger manual |
| POST | `/v1/loggers/{id}/ingest` | Añade datos a un logger |
| GET | `/v1/loggers/{id}/filter` | Líneas que cumplen `regex`, opcionalmente siguiendo las nuevas |
| GET | `/v1/loggers/{id}/events` | Eventos en NDJSON o texto, opcionalmente siguiendo los nuevos |
| GET | `/v1/loggers/{id}/stats` | Estadísticas de ejecución |
| GET | `/v1/loggers/{id}/archive` | Bloques archivados |
| GET | `/v1/loggers/{id}/archive/{block}` | Descarga un bloque archivado (gzip) |

Las API keys y los owners de cada logger (`/v1/loggers/{id}/apiKeys`, `/v1/loggers/{id}/owners`) siguen funcionando pero están obsoletos: usa las API keys del proyecto. Consulta la [referencia de la API](/es/docs/logs/v1/api-reference/).
