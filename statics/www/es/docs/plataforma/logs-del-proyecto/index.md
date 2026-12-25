# Logs del proyecto

Cada proyecto tiene un logger en InstantLogs: `logger-<uuid>` para el proyecto `project-<uuid>` (el id del proyecto sin el prefijo `project-`). La plataforma escribe ahí los logs de tus lambdas, de tus contenedores y de las peticiones que Glue sirve para tu proyecto, así que en un solo sitio ves todo lo que pasó en una petición.

El logger del proyecto se crea la primera vez que se usa y no se puede borrar. Cualquier identidad del proyecto puede leerlo y escribir en él. Su id anterior, `logger-project-<project-id>`, sigue funcionando como alias.

## Qué se registra

Cada evento tiene un mensaje y metadatos. Todos tienen `project_id`, `source`, `level` y, cuando lo hay, `request_id`.

| `source` | Qué | Metadatos |
|---|---|---|
| `lambda` | `console.log/info/warn/error/debug`, excepciones no capturadas (con su pila de JavaScript), timeouts y errores de compilación de cada invocación | `resource_id` (el id de la lambda), `request_id`, `level` (`debug`, `info`, `warn`, `error`), `type` (`console`, `exception`, `limit`) |
| `run` | El stdout y el stderr de cada contenedor | `resource_id` (el id del despliegue), `service`, `container`, `stream`, `level` (`info` para stdout, `error` para stderr, o el de la línea, ver más abajo), `type: container` |
| `glue` | Una línea de log de acceso por cada petición a los hosts del proyecto, y por cada llamada que el proyecto hace a los servicios de la plataforma con sus credenciales, como `GET app.example.com /api 200 512B 3ms` | `host`, `method`, `path`, `status`, `bytes`, `duration_ms`, `remote`, `user_agent`, `request_id`, `route_project` (el proyecto al que pertenece el host), `level` (`error` para 5xx, `warn` para 4xx), `type: access` |

El `request_id` es el mismo en el log de acceso de Glue y en los logs de la lambda que sirvió la petición. En una lambda, `requestId()` (o `header("X-Request-Id")`) lo devuelve.

Una línea de un contenedor que sea un objeto JSON con un texto `level` (`debug`, `info`, `warn`, `error`...) toma ese nivel. En Go, `log` escribe en stderr y todo parece un `error`; usa `slog.New(slog.NewJSONHandler(os.Stderr, nil))`.

Límites:

- Lambdas: los mensajes de más de 16 KiB se recortan, y una invocación registra como mucho 200 líneas de consola (una última línea dice cuántas se descartaron).
- Contenedores: las líneas de más de 16 KiB se recortan (`truncated: true`).
- Los logs nunca ralentizan tu código: la plataforma guarda los eventos en un búfer y los descarta si el búfer se llena.
- Las lambdas y los servicios creados antes de que existieran los proyectos no envían logs.

## Leer los logs

Con la [CLI hola](/es/docs/cli/comandos/):

```bash
hola logs -f                    # logs del proyecto en directo
hola logs --source lambda --tail 50
hola logs --request-id <id>     # todo lo de una petición
```

Con la API, usando una API key del proyecto:

`$HOLA_LOGGER_ID` es el id del logger del proyecto: `logger-` más el id del proyecto sin `project-` (en una shell, `HOLA_LOGGER_ID=logger-${HOLA_PROJECT_ID#project-}`).

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$HOLA_LOGGER_ID/events?format=ndjson" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

`format` es `ndjson` (un evento JSON por línea) o `text`; añade `follow` para mantener la conexión abierta y recibir los eventos nuevos, y `regex=` para filtrarlos.

## Escribir tus propios eventos

`POST /v1/ingest` añade eventos al logger del proyecto del llamante. El cuerpo es un evento por línea; `?source=` y `?level=` fijan sus metadatos. El `project_id` es siempre el proyecto del llamante.

```bash
echo "payment received" | curl -X POST "https://instantlogs.hola.cloud/v1/ingest?source=billing&level=info" \
  -H "Api-Key: $HOLA_API_KEY" -H "Api-Secret: $HOLA_API_SECRET" --data-binary @-
```

También acepta eventos enmarcados con metadatos (`Content-Type: application/x-holacloud-logframe-v1`), el formato que usan los servicios de la plataforma.

## Endpoints

| Endpoint | |
|---|---|
| `GET /v1/project/logger` | El logger del proyecto del llamante, creado si no existe |
| `POST /v1/ingest` | Añade eventos al logger del proyecto |
| `GET /v1/loggers` | Los loggers del proyecto, primero el logger del proyecto |
| `POST /v1/loggers` | Crea otro logger (manual) en el proyecto |
| `GET /v1/loggers/{id}/events?format=ndjson\|text&follow&regex=` | Lee eventos |
| `GET /v1/loggers/{id}/filter`, `/stats` | Filtra líneas, estadísticas |

Las API keys y los owners de cada logger (`/v1/loggers/{id}/apiKeys`, `/owners`) siguen funcionando pero están obsoletos: usa las API keys del proyecto. Consulta la [documentación de InstantLogs](/es/docs/logs/) para el resto de la API.
