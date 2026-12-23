# Comandos

Flags comunes: `--json`, `--env <name>`, `-m <file>` (por defecto `hola.yaml`). `hola <command> -h` lista las flags de cada comando.

| Comando | Qué hace |
|---|---|
| `hola init [--project n] [--env prod] [--project-id id] [--domain d] [--force]` | Escribe un `hola.yaml` mínimo. Sin `--project-id` usa el proyecto de la API key guardada, si la hay. No sobrescribe sin `--force`. |
| `hola validate` | Comprueba el manifiesto, los ficheros y los marcadores. `{"valid","errors","warnings"}` con `--json`. |
| `hola login [--domain d] [--api-key k] [--api-secret-stdin]` | Comprueba la key y la guarda en `~/.config/hola/credentials.json` (permisos 0600), por dominio y proyecto. Sin flags la pide si hay terminal. |
| `hola logout [--domain d] [--project-id id]` | Borra las keys guardadas. |
| `hola whoami` | El proyecto y el tipo de credencial que ve la plataforma; avisa (código de salida 3) si la key no es del proyecto del entorno. |
| `hola plan [--prune] [--skip-routers] [--verbose] [--exit-code]` | Lee el estado actual y muestra el diff. Con `--exit-code` sale con 10 si hay cambios. |
| `hola deploy [--prune] [--yes] [--skip-routers]` | Aplica el plan. Idempotente. |
| `hola logs [-f] [--source lambda\|run\|glue] [--tail 100] [--since 10m] [--grep re] [--request-id id]` | Los [logs del proyecto](/es/docs/plataforma/logs-del-proyecto/). `--json` da un evento JSON por línea. |
| `hola pull [--dir .] [--force] [--skip-routers]` | Exporta el proyecto a `hola.yaml`: lambdas (código y entradas), bases de datos, colecciones e índices, la web estática (configuración y ficheros), buckets, contenedores (`tag:`) y nombres de secretos. |
| `hola secrets set NAME [--from-env VAR]`, `list`, `unset NAME` | Guarda (por stdin o desde una variable), lista (presente o falta) o borra los secretos del proyecto. Nunca imprime valores. |
| `hola open` | Imprime la URL del proyecto (su primer host verificado). |
| `hola dev [--port-base 18000] [--platform-bin dir] [--once] [--prune] [--no-watch]` | La [nube local](/es/docs/cli/nube-local/). |
| `hola dev install [--src dir] [--bin dir]` | Compila los binarios de la plataforma para `hola dev`. |
| `hola mcp` | Servidor MCP por stdio para agentes de IA (consulta [Agentes de IA y MCP](/es/docs/cli/agentes-ia/)). |
| `hola docs` | Imprime la guía para agentes de IA. |
| `hola version` | La versión. |

## plan y deploy

Orden: bases de datos → colecciones → índices → bucket → ficheros estáticos → buckets → lambdas → secretos (huérfanos) → contenedores → routers.

Acciones del plan: `create`, `update`, `delete`, `noop`, `orphan`, `missing` (un secreto sin valor) y `skip` (schedules, `--skip-routers`, contenedores en `hola dev`).

- **Bases de datos, colecciones, índices**: se crean si faltan. Un índice que cambia de definición se borra y se vuelve a crear.
- **Ficheros estáticos**: solo se suben los que han cambiado.
- **Lambdas**: se crean o se actualizan por nombre, modificando solo los campos que cambian.
- **Routers**: los routers `lambda` y `static` son de `hola` y se sustituyen por un router `static` en `static.path`, routers `lambda` en los prefijos literales de las rutas de las lambdas (`/api/patterns/{id}` → `/api/patterns`; sin web estática, un único router `lambda` en `/`) y un router `container` por cada contenedor con `path`. Usan **todos los hosts verificados** del proyecto, salvo donde un router que no es de `hola` (un `proxy`, por ejemplo) ya sirve la misma ruta. Los routers que no son de `hola` se conservan tal cual. Los dominios propios se añaden y se verifican en la consola.
- **Huérfanos** (`orphan`): recursos del proyecto que no están en el manifiesto (bases de datos, y las colecciones e índices de las bases de datos gestionadas, ficheros del bucket, lambdas; con las claves `buckets`/`containers`, también buckets y servicios de Run; secretos de los contenedores). Solo se borran con `--prune` (los buckets con ficheros nunca; los contenedores se detienen). Sin terminal, borrar exige además `--yes`.
- En un terminal y sin `--yes`, `deploy` pide confirmación si hay cambios.

Si la plataforma no acepta API keys en la API de proyectos, `plan` y `deploy` fallan con `routers_unavailable`; `--skip-routers` despliega todo lo demás sin tocar los routers.

## pull

- Sustituye los ids por marcadores (`${db.main}`, `${bucket.site}`), así que el código exportado se puede desplegar en otro entorno. Un fichero local cuyo código, con sus marcadores rellenados, es el código de la plataforma se deja como está.
- Contenedores: `tag:` con el tag desplegado, `port`, `cpu`, `memory`, `path` (de su router) y `env`. Los secretos se exportan solo por nombre.
- Si ya hay un `hola.yaml`, **añade** lo que falta (conservando comentarios y orden); lo que difiere se informa como conflicto y solo se sobrescribe con `--force`. Nunca sobrescribe ficheros locales sin `--force` (código de salida 1 si hay conflictos).

## secrets

```sh
hola secrets set API_TOKEN                 # valor por stdin (sin eco en un terminal)
printf %s "$TOKEN" | hola secrets set API_TOKEN
hola secrets set API_TOKEN --from-env TOKEN
hola secrets list                          # presente o falta
hola secrets unset API_TOKEN
```

`hola secrets set` guarda el valor como secreto del proyecto del entorno en Glue, cifrado y de solo escritura. `NAME` tiene que estar en `secrets:` de `hola.yaml`. Las lambdas leen el valor nuevo con `hola.secret("NAME")` en 30 segundos; los contenedores lo reciben en su siguiente `hola deploy` (el plan los redespliega). Los valores nunca aparecen en la salida. Los secretos son por proyecto: desplegar el mismo repositorio en otro proyecto necesita `hola secrets set` también allí.

## Variables de entorno

| Variable | Uso |
|---|---|
| `HOLA_API_KEY`, `HOLA_API_SECRET` | La API key del proyecto; tienen prioridad sobre `credentials.json` y nunca tocan el disco. |
| `HOLA_ENV` | Entorno por defecto. |
| `HOLA_PROJECT_ID` | Proyecto de los entornos sin `project_id` (elige la key guardada para él; sin ella, el proyecto de la API key que se use). |
| `HOLA_DOMAIN` | Dominio de la plataforma (sustituye al del manifiesto; para pruebas locales). |
| `HOLA_PLATFORM_SCHEME` | `https` (por defecto) o `http`. |
| `HOLA_PLATFORM_PORT` | Puerto de Glue (por defecto, ninguno). |
| `HOLA_CONFIG_DIR` | Directorio de configuración (por defecto `$XDG_CONFIG_HOME/hola` o `~/.config/hola`). |
| `HOLA_DOCKER` | Binario de Docker para `build`/`image` (por defecto `docker`). |
| `HOLA_DEV_BIN` | Directorio de los binarios de la plataforma de `hola dev` (y destino de `hola dev install`). |
| `HOLA_SRC` | Copia de los repositorios de la plataforma para `hola dev install`. |

La CLI llama a los servicios a través de Glue en `<service>.<domain>` (`projects`, `lambda`, `inceptiondb`, `files`, `instantlogs` y `run`) con las cabeceras `Api-Key`/`Api-Secret`, y al registry `run.<domain>/v2` con la misma key como credenciales HTTP Basic.

## Códigos de salida y errores

Los errores son `{"code", "message", "hint"}`: en stdout con `--json`, si no en stderr, más `status`, `service` y `request` cuando vienen de la plataforma. Un `deploy --json` que falla a mitad devuelve `{"ok": false, "applied": [...], "error": {...}}`.

| Código | Significado |
|---|---|
| 0 | Bien |
| 1 | Error de la plataforma o inesperado (`routers_unavailable`, conflictos de `pull`...) |
| 2 | Uso incorrecto o manifiesto no válido (`usage`, `invalid_manifest`, `invalid_template`, `unknown_env`, `missing_secrets`, `unknown_secret`, `no_containers`) |
| 3 | Credenciales (`missing_credentials`, `unauthenticated`, `forbidden`, `project_mismatch`) |
| 4 | Hace falta confirmación (`confirmation_required`: añade `--yes`; `app_mismatch`: `--replace-app`) |
| 5 | La plataforma no responde (`network_error`, `dns_error`) |
| 10 | `plan --exit-code` con cambios pendientes |

## El proyecto tiene otra app

Cada despliegue guarda en el proyecto el `project:` del manifiesto. Cuando la última app desplegada allí era otra, `hola plan` lo dice al principio (`app.mismatch` con `--json`) y `hola deploy` se detiene con `app_mismatch`: normalmente es un proyecto o una API key equivocados. Para reemplazar esa app, o tras renombrar `project:`, nómbrala: `hola deploy --replace-app <app desplegada>`. `--yes` no basta.
