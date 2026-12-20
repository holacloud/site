# Nube local: hola dev

`hola dev` levanta HolaCloud en tu máquina para el proyecto del directorio actual, con un solo comando:

```sh
cd my-app
hola dev
#   App:  http://my-app.localhost:18000/
#   Logs: hola logs --env dev -f
```

1. Arranca la plataforma en `127.0.0.1`: Glue, InceptionDB, InstantLogs, Lambda y Files. Los contenedores de Run todavía no están soportados: el plan lista los `containers` del manifiesto como `skip` (con un aviso) y despliega todo lo demás, sin sus routers.
2. La primera vez siembra un usuario de desarrollo, el proyecto, una API key del proyecto y el host verificado `<project>.localhost`.
3. Despliega `hola.yaml` en el entorno **`dev`** con el mismo código que `hola deploy`. No hace falta declarar `dev` en el manifiesto, ni un `project_id`: basta con el `hola.yaml` que escribe `hola init`.
4. Vigila el manifiesto, el directorio estático y los ficheros de las lambdas, y redespliega en cuanto dejan de cambiar (300 ms), imprimiendo qué cambió y qué se aplicó. Un manifiesto roto se informa, pero `hola dev` sigue en marcha: arréglalo y guarda.
5. Ctrl+C para todos los servicios. Si un servicio se cae, `hola dev` muestra las últimas líneas de su log y para todo (código de salida 1).

`*.localhost` resuelve a `127.0.0.1` en los navegadores y en Linux.

## El entorno dev en los demás comandos

Mientras `hola dev` está en marcha, `--env dev` (o `HOLA_ENV=dev`) apunta a esa nube local desde `plan`, `deploy`, `logs`, `open` y las herramientas MCP (`env: "dev"`):

```sh
hola logs --env dev -f
hola plan --env dev
hola open --env dev        # http://<project>.localhost:18000/
hola dev --once            # despliega en la nube local que ya está en marcha y sale
```

Sin `hola dev` en marcha, `--env dev` falla con `dev_not_running` (código de salida 5). Si el manifiesto declara un entorno `dev`, ese gana y la nube local no se usa.

## Datos

Todo vive en `.hola/dev/` dentro del proyecto, que lleva su propio `.gitignore`:

| Fichero | Qué es |
|---|---|
| `state.json` | Dónde está la nube en marcha (pid, puertos, proyecto, URL); se borra al parar |
| `secrets.json` (0600) | La clave de identidad de Glue, las credenciales de las bases de datos de los servicios, la API key del proyecto `dev` |
| `data/` | Datos de InceptionDB, Files e InstantLogs: se conservan entre arranques |
| `logs/<service>.log` | Salida de cada servicio |

`rm -rf .hola/dev` empieza de cero.

## Puertos

Desde `--port-base` (18000 por defecto) usa 10 puertos: Glue en la base, InceptionDB +1, Files +2, Lambda +3/+4, InstantLogs +5. Si un puerto está ocupado falla con `port_in_use`: para la otra nube o usa otra base (`--port-base 18100`). Dos proyectos a la vez necesitan bases distintas.

## Seguridad

Glue escucha solo en `127.0.0.1` en modo de desarrollo: el login de desarrollo solo existe en esa máquina y en los hosts `*.localhost`. Los servicios reciben un entorno mínimo (sin tus variables `HOLA_*`). Las lambdas pueden llamar a `*.localhost`, solo en local.

## Binarios de la plataforma

`hola dev` busca los binarios `glue2`, `inceptiondb-saas`, `instantlogs-saas`, `lambdas` y `files` en `--platform-bin`, si no en `$HOLA_DEV_BIN`, si no en `~/.local/share/hola/bin` (`$XDG_DATA_HOME/hola/bin`) y por último en el `PATH`. `hola dev install` los compila desde una copia de los repositorios de la plataforma:

```sh
HOLA_SRC=~/src/holacloud hola dev install     # -> ~/.local/share/hola/bin
hola dev install --src <dir> --bin <dir>      # otro destino
```

## hola dev --json

Para agentes de IA: un objeto JSON por línea, con `event` y `ts`.

| `event` | Campos |
|---|---|
| `starting`, `progress` | `project`, `dir`, `ports` / `step` |
| `started` | `env`, `project_id`, `endpoint`, `ports`, `pid`, `logs_dir` |
| `deployed` | `applied` (cambios aplicados), `summary`, `warnings`, `trigger` (los ficheros que lo dispararon; `null` la primera vez), `duration_ms`, `url` |
| `url` | `url`, `host`, `project_id`, `env`, `logs` |
| `watching`, `changed` | `paths` |
| `error` | `phase` (`manifest`, `start`, `deploy`, `service`) y `error` (`{code, message, hint}`) |
| `stopping`, `stopped` | |

Un agente puede lanzar `hola dev --json` en segundo plano, esperar al evento `url`, probar la app en esa URL, editar ficheros, esperar al siguiente `deployed` (o `error`) y leer los logs con `hola logs --env dev --json`.
