# El manifiesto hola.yaml

`hola.yaml`, en la raíz del repositorio de tu aplicación, describe todo lo que necesita el proyecto. `hola deploy` hace que un entorno coincida con él.

```yaml
project: secuenciador                 # nombre lógico (obligatorio)

environments:                         # al menos uno
  staging: { project_id: project-... }
  prod:    { project_id: project-... } # domain por defecto: hola.cloud
  # app: {}                           # sin project_id: el proyecto de la API key

static:                               # web estática servida desde un bucket
  dir: public/                        # directorio local (obligatorio)
  path: /                             # ruta donde se sirve (por defecto /)
  spa: false                          # true: las rutas desconocidas sirven el índice
  bucket: site                        # nombre del bucket (se crea si falta; por defecto site)
  index: index.html                   # documento índice (por defecto index.html)

lambdas:
  - { name: save, method: POST, path: /api/patterns, file: api/save.js }
  - { name: load, method: GET, path: "/api/patterns/{id}", file: api/load.js }
  # language: javascript (por defecto) | static-html | static-css | static-js

databases:
  main:                               # nombre de la base de datos
    collections:
      patterns:
        indexes:
          - { name: by-id, field: id, type: map }       # map (por defecto) | fts: field
          - { name: by-date, type: btree, fields: [created_at], unique: false, sparse: false }

buckets: [uploads]                    # buckets además del de static
queues: [jobs]                        # colas de Queues
kv: [sessions]                        # colecciones de KVNode

config:                               # configuración NO secreta del proyecto, versionada en git
  GREETING: hola
  MODE: prod

secrets: [API_TOKEN]                  # solo nombres: hola secrets set API_TOKEN

containers:                           # servicios de Run (Docker)
  - name: api                         # repositorio <project-id>/api en el registry de Run
    build: svc/                       # docker build de este directorio...
    # image: nginx:1.27               # ...o una imagen de Docker...
    # tag: v3                         # ...o un tag ya subido al registry del proyecto
    port: 8080                        # puerto interno (por defecto 8080)
    path: /svc                        # router container de Glue (opcional)
    env: { MODE: dev }                # se suma a config (y lo sustituye)
    cpu: 0.5                          # por defecto 0.5
    memory: 512Mi                     # por defecto 512Mi (Ki/Mi/Gi, K/M/G o bytes)

schedules:                            # SOLO se validan (la plataforma aún no tiene cron)
  - { name: nightly, cron: "0 3 * * *", call: "lambda:save" }   # o http: /ruta
```

Notas:

- Las rutas con `{...}` dentro de un mapa en línea van entre comillas: `path: "/api/patterns/{id}"` (sintaxis de YAML).
- Las rutas relativas (`file`, `static.dir`, `build`) parten del directorio de `hola.yaml`.
- **Claves desconocidas**: en el primer nivel son un *aviso*, para que los manifiestos con secciones futuras sigan funcionando con una CLI anterior; dentro de una sección conocida son un *error* con el número de línea (erratas como `methd`).
- Los recursos se identifican por nombre: una base de datos por su clave, una colección, un índice, un bucket por `static.bucket` o `buckets`, una lambda por `name` y un contenedor por `name` (el servicio de Run `<project-id>/<name>`).
- Las lambdas no deben estar bajo la ruta de la web estática: con `static.path: /`, ponlas bajo un prefijo como `/api/`.

## Entornos

Cada entorno es un proyecto (`project_id`) y, opcionalmente, otra instalación de la plataforma (`domain`, `hola.cloud` por defecto). El entorno de un comando es `--env <name>`, si no `HOLA_ENV`, y si no el único del manifiesto. `dev`, cuando el manifiesto no lo declara, es la nube local de [hola dev](/es/docs/cli/nube-local/).

Con un `project_id`, la API key que se usa debe pertenecer a ese proyecto: si no, el comando falla con `project_mismatch`, así que una key equivocada nunca despliega en otro proyecto.

### Un repositorio, varios proyectos

`project_id` es opcional. Un entorno sin él (`app: {}`) apunta al proyecto de `HOLA_PROJECT_ID` cuando esa variable está definida (con la key que `hola login` guardó para él) y, si no, al proyecto de `HOLA_API_KEY`, de la carpeta donde ejecutaste `hola login` o del último `hola login` de ese dominio. Así el mismo `hola.yaml`, sin ids, despliega en cualquier proyecto:

```sh
hola login                                # choose project 1: this folder uses it
hola deploy
hola login --browser                      # choose project 2: now it uses this one
hola deploy
HOLA_PROJECT_ID=project-<1> hola deploy   # back to project 1, with its stored key
```

`hola plan` y `hola deploy` muestran el proyecto de destino en su primera línea y, en un terminal, `deploy` pide confirmación con su id. [Despliega tu primera app](/es/docs/cli/primera-app/) lo usa para desplegar un repositorio en dos proyectos.

## Web estática

`static` sube `dir` a un bucket del proyecto y lo sirve con un router `static` en `path` (consulta [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/)). Solo se suben los ficheros que han cambiado (tamaño y SHA-256). El tipo de contenido sale de la extensión. Los ficheros cuyo nombre empieza por `.` no se publican, salvo `.well-known`.

`headers` añade cabeceras de respuesta, también a los errores:

```yaml
static:
  dir: public/
  headers:
    X-Frame-Options: DENY
    Content-Security-Policy: "default-src 'self'; frame-ancestors 'none'"
```

Si `headers` está presente, la web tiene exactamente esas (`{}` las quita todas); si no, conserva las que tuviera. Hasta 32 cabeceras y 8 KiB. No se aceptan `Set-Cookie`, `Content-Length`, `ETag` ni otras que son de la plataforma.

## Lambdas

Cada lambda tiene un `name`, un `method`, un `path`, un `file` y, opcionalmente, un `language`. Se crean o se actualizan por nombre. `hola` enruta el prefijo literal de la ruta de cada lambda hacia las lambdas del proyecto (`/api/patterns/{id}` → `/api/patterns`).

### Código compartido

`include` pone otros archivos antes del código de la lambda, en orden:

```yaml
lambdas:
  - { name: save, method: POST, path: /api/items, file: api/save.js, include: [lib/util.js] }
```

Todo forma un solo script: las funciones de `lib/util.js` se usan directamente, sin `import`, y un nombre declarado con `let` o `const` no se puede repetir. Para paquetes npm, consulta [el runtime](/es/docs/lambda/v1/runtime/).

### Marcadores en el código de las lambdas

Al desplegar, el código de cada lambda se rellena con los ids del entorno:

| Marcador | Valor |
|---|---|
| `${db.<name>}` | Id de la base de datos `<name>` en el entorno |
| `${bucket.<name>}` | Id del bucket `<name>` (`static.bucket` o `buckets`) |
| `${env}` | Nombre del entorno |
| `${config.<KEY>}` | Valor de `KEY` en `config` (no secreto; mejor `hola.config("KEY")`, que se lee en ejecución) |

```javascript
var DB = "${db.main}";
hola.fetch("inceptiondb", "/v1/databases/" + DB + "/collections/patterns:insert", {...});
```

Solo esos espacios de nombres son marcadores: los *template literals* de JavaScript (`` `${name}` ``) no se tocan, pero `` `${config.x}` `` sí es un marcador (escríbelo `$${config.x}` si es JavaScript). Un nombre desconocido (`${db.other}`) es un error de `hola validate`. Para escribir el texto literal `${db.main}`, usa `$${db.main}`.

## Bases de datos

Las bases de datos, las colecciones y los índices se crean si faltan. Un índice que cambia de definición se borra y se vuelve a crear. Tipos de índice: `map` (un `field`, el tipo por defecto), `btree` (`fields`, `unique`, `sparse`) y `fts` (búsqueda de palabras en un `field`).

## Buckets

`buckets: [uploads, ...]` crea buckets de Files además del de `static` (`${bucket.uploads}` da su id en el código de las lambdas). Con la clave `buckets` presente (aunque sea `buckets: []`), los demás buckets del proyecto son huérfanos. `--prune` solo borra los vacíos: un bucket con ficheros sigue como huérfano (`no_prune: true` en el plan) y hay que vaciarlo en la consola. Sin la clave `buckets`, los buckets que no son el de `static` no se tocan.

## Queues y KVNode

`queues: [jobs]` crea colas de [Queues](/es/docs/queues/) y `kv: [sessions]` colecciones de [KVNode](/es/docs/kvnode/). Con la clave presente, las que no estén en ella son huérfanas, y `--prune` solo borra las vacías. Las colas viven en memoria: tras un reinicio del servicio, el siguiente deploy las vuelve a crear. `hola dev` no ejecuta estos servicios.

## Configuración y secretos

Las dos cosas son **por proyecto** y las guarda Glue: los valores de un proyecto nunca llegan a otro, así que el mismo `hola.yaml` desplegado en dos proyectos puede tener dos secretos distintos.

- `config: {KEY: value}` son valores **no secretos**, versionados en git. `hola deploy` los guarda como la configuración del proyecto (plan `create`/`update`/`noop`; con la clave `config` presente, las claves del proyecto que no están en ella son huérfanas y `--prune` las borra).
  - Las lambdas los leen en ejecución con `hola.config("KEY")` (consulta [Runtime JavaScript](/es/docs/lambda/v1/runtime/)): un cambio les llega en 30 segundos, sin redesplegar las lambdas.
  - Los contenedores los reciben como variables de entorno (el `env` del contenedor los sustituye); un cambio redespliega los contenedores.
  - `${config.KEY}` sigue funcionando en el código de las lambdas, pero escribe el valor en el código al desplegar.
- `secrets: [NAME]` declara **solo los nombres**. Los valores nunca están en `hola.yaml`, en el plan ni en ninguna salida: los guardas tú con `hola secrets set NAME` (consulta [Comandos](/es/docs/cli/comandos/)). Glue los guarda cifrados (AES-256-GCM) y **de solo escritura**: ninguna API los devuelve.
  - Las lambdas los leen con `hola.secret("NAME")`; los contenedores los reciben como variables de entorno en su siguiente despliegue.
  - El plan muestra cada secreto como `noop` (presente) o `missing`; mientras alguno esté `missing`, `hola deploy` se niega a ejecutarse (`missing_secrets`, código de salida 2) y no cambia nada. Con la clave `secrets` presente, los secretos del proyecto que no están en ella son huérfanos.
- Nombres: `^[A-Z_][A-Z0-9_]{0,63}$` (`HOLA_*` está reservado para la plataforma); como mucho 200 entradas de cada tipo, 32 KiB por valor y 256 KiB por proyecto.
- En los contenedores, de mayor a menor precedencia: las variables `HOLA_*` de la plataforma, los secretos por contenedor de Run (legado), los secretos del proyecto, el `env` del contenedor y la configuración del proyecto.

## Contenedores

Cada contenedor es un servicio de Run, el repositorio `<project-id>/<name>` de su registry. Su imagen sale de **una** de:

- `build: dir/`: un `docker build` local del directorio (con su `Dockerfile`). El tag es `build-<hash>` del contexto, así que sin cambios no hay build ni subida.
- `image: ref`: una imagen de Docker (se descarga si no está en local). El tag es `img-<hash of the reference>`: un tag mutable (`latest`) que cambia de contenido **no** se detecta; usa versiones o digests.
- `tag: v3`: un tag ya subido al registry del proyecto (no hace falta Docker). Es lo que escribe `hola pull`, y es la forma de volver a una versión anterior.

Al desplegar, `hola` guarda la configuración (`port`, `cpu`, `memory`, `env` = `config` + `env`; los demás ajustes de Run, como los volúmenes, se conservan) y, cuando el tag cambia, sube la imagen a `run.hola.cloud` con la API key del proyecto, sin `docker push` ni `docker login`. Después espera a que el despliegue esté en marcha, o falla con `deploy_failed` (`hola logs --source run` muestra la salida del contenedor). La subida necesita Docker 25 o posterior.

Los valores de `env` admiten los marcadores de las lambdas (`${db.main}`, `${bucket.uploads}`, `${env}`, `${config.KEY}`), así que un contenedor no tiene que buscar sus recursos: `env: { DB_ID: "${db.main}" }`.

Con `path`, el contenedor se sirve en esa ruta con un router `container` (consulta [Enrutado](/es/docs/plataforma/enrutado/)). Sin `path` no se enruta, por ejemplo un *worker*. Las rutas de los contenedores deben ser distintas de la ruta de la web estática y de los prefijos de las lambdas.

Con la clave `containers` presente (aunque sea `[]`), los demás servicios de Run del proyecto son huérfanos. Run no tiene API para borrar servicios, así que `--prune` los **detiene** y quita sus routers de contenedores. Un contenedor del manifiesto que está detenido se reanuda en el siguiente deploy.

## Schedules (solo validación)

`schedules: [{name, cron, call: lambda:<name> | http: <path>}]` se valida (cron de 5 campos o `@daily`..., la lambda debe existir) pero **no se despliega**: la plataforma todavía no tiene tareas recurrentes (el [Scheduler](/es/docs/scheduler/) es una cola de tareas diferidas de una sola vez). El plan muestra cada schedule como `skip`, que no cuenta como cambio.

> **Los schedules no se ejecutan.** `hola validate`, `hola plan` y `hola deploy` muestran un aviso cuando `hola.yaml` tiene `schedules:`. Hasta que la plataforma tenga cron, llama a la lambda desde uno externo.

## Ejemplos

[hola-starter](https://github.com/holacloud/hola-starter) usa todas las secciones salvo `schedules`; [Despliega tu primera app](/es/docs/cli/primera-app/) lo recorre paso a paso.

El directorio `examples/` del repositorio de `hola` (próximamente) tiene tres proyectos completos:

- `secuenciador`: una página estática, dos lambdas (`POST /api/patterns`, `GET /api/patterns/{id}`) y una base de datos con un índice; las lambdas reciben el id de la base de datos con `${db.main}`.
- `calculadora`: una página estática y una lambda (`POST /api/calc`).
- `tablon`: una página estática, una lambda que lee `config` y `${bucket.tablon-adjuntos}`, un bucket extra y un contenedor Go (`build: notas/`, en `/notas`) con `config`, `env` y el secreto `ADMIN_TOKEN`.
