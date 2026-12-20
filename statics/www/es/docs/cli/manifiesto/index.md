# El manifiesto hola.yaml

`hola.yaml`, en la raíz del repositorio de tu aplicación, describe todo lo que necesita el proyecto. `hola deploy` hace que un entorno coincida con él.

```yaml
project: secuenciador                 # nombre lógico (obligatorio)

environments:                         # al menos uno
  staging: { project_id: project-... }
  prod:    { project_id: project-... } # domain por defecto: hola.cloud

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

config:                               # configuración NO secreta, versionada en git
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

Cada entorno es un proyecto distinto (`project_id`) y, opcionalmente, otra instalación de la plataforma (`domain`, `hola.cloud` por defecto). El entorno de un comando es `--env <name>`, si no `HOLA_ENV`, y si no el único del manifiesto. `dev`, cuando el manifiesto no lo declara, es la nube local de [hola dev](/es/docs/cli/nube-local/).

La API key que se usa debe pertenecer al proyecto del entorno: si no, el comando falla con `project_mismatch`, así que una key equivocada nunca despliega en otro proyecto.

## Web estática

`static` sube `dir` a un bucket del proyecto y lo sirve con un router `static` en `path` (consulta [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/)). Solo se suben los ficheros que han cambiado (tamaño y SHA-256). El tipo de contenido sale de la extensión. Los ficheros cuyo nombre empieza por `.` no se publican, salvo `.well-known`.

## Lambdas

Cada lambda tiene un `name`, un `method`, un `path`, un `file` y, opcionalmente, un `language`. Se crean o se actualizan por nombre. `hola` enruta el prefijo literal de la ruta de cada lambda hacia las lambdas del proyecto (`/api/patterns/{id}` → `/api/patterns`).

### Marcadores en el código de las lambdas

Al desplegar, el código de cada lambda se rellena con los ids del entorno:

| Marcador | Valor |
|---|---|
| `${db.<name>}` | Id de la base de datos `<name>` en el entorno |
| `${bucket.<name>}` | Id del bucket `<name>` (`static.bucket` o `buckets`) |
| `${env}` | Nombre del entorno |
| `${config.<KEY>}` | Valor de `KEY` en `config` (no secreto) |

```javascript
var DB = "${db.main}";
hola.fetch("inceptiondb", "/v1/databases/" + DB + "/collections/patterns:insert", {...});
```

Solo esos espacios de nombres son marcadores: los *template literals* de JavaScript (`` `${name}` ``) no se tocan, pero `` `${config.x}` `` sí es un marcador (escríbelo `$${config.x}` si es JavaScript). Un nombre desconocido (`${db.other}`) es un error de `hola validate`. Para escribir el texto literal `${db.main}`, usa `$${db.main}`.

## Bases de datos

Las bases de datos, las colecciones y los índices se crean si faltan. Un índice que cambia de definición se borra y se vuelve a crear. Tipos de índice: `map` (un `field`, el tipo por defecto), `btree` (`fields`, `unique`, `sparse`) y `fts` (búsqueda de palabras en un `field`).

## Buckets

`buckets: [uploads, ...]` crea buckets de Files además del de `static` (`${bucket.uploads}` da su id en el código de las lambdas). Con la clave `buckets` presente (aunque sea `buckets: []`), los demás buckets del proyecto son huérfanos. `--prune` solo borra los vacíos: un bucket con ficheros sigue como huérfano (`no_prune: true` en el plan) y hay que vaciarlo en la consola. Sin la clave `buckets`, los buckets que no son el de `static` no se tocan.

## Configuración y secretos

- `config: {KEY: value}` son valores **no secretos**, versionados en git. Llegan a cada contenedor como variables de entorno (el `env` del contenedor los sustituye) y a las lambdas como marcadores `${config.KEY}`. Las lambdas no tienen variables de entorno: el valor se escribe en el código al desplegar, así que nunca debe ser secreto.
- `secrets: [NAME]` declara **solo los nombres**. Los valores nunca están en `hola.yaml`, en el plan ni en ninguna salida; se guardan en la plataforma con `hola secrets set NAME` (consulta [Comandos](/es/docs/cli/comandos/)). Run los guarda por contenedor y los inyecta como variables de entorno en el siguiente despliegue.
- El plan muestra cada secreto como `noop` (presente) o `missing`; `hola deploy` se niega a desplegar un contenedor al que le falta un secreto (`missing_secrets`) y no cambia nada. Cambiar un secreto redespliega el contenedor.
- Los secretos son solo para contenedores: las lambdas no tienen secretos. Los nombres válidos tienen letras, dígitos y `_`; `HOLA_*` está reservado (Run pone esas variables), y un nombre no puede estar a la vez en `config`/`env` y en `secrets`.

## Contenedores

Cada contenedor es un servicio de Run, el repositorio `<project-id>/<name>` de su registry. Su imagen sale de **una** de:

- `build: dir/`: un `docker build` local del directorio (con su `Dockerfile`). El tag es `build-<hash>` del contexto, así que sin cambios no hay build ni subida.
- `image: ref`: una imagen de Docker (se descarga si no está en local). El tag es `img-<hash of the reference>`: un tag mutable (`latest`) que cambia de contenido **no** se detecta; usa versiones o digests.
- `tag: v3`: un tag ya subido al registry del proyecto (no hace falta Docker). Es lo que escribe `hola pull`, y es la forma de volver a una versión anterior.

Al desplegar, `hola` guarda la configuración (`port`, `cpu`, `memory`, `env` = `config` + `env`; los demás ajustes de Run, como los volúmenes, se conservan) y, cuando el tag cambia, sube la imagen a `run.hola.cloud` con la API key del proyecto, sin `docker push` ni `docker login`. Después espera a que el despliegue esté en marcha, o falla con `deploy_failed` (`hola logs --source run` muestra la salida del contenedor). La subida necesita Docker 25 o posterior.

Con `path`, el contenedor se sirve en esa ruta con un router `container` (consulta [Enrutado](/es/docs/plataforma/enrutado/)). Sin `path` no se enruta, por ejemplo un *worker*. Las rutas de los contenedores deben ser distintas de la ruta de la web estática y de los prefijos de las lambdas.

Con la clave `containers` presente (aunque sea `[]`), los demás servicios de Run del proyecto son huérfanos. Run no tiene API para borrar servicios, así que `--prune` los **detiene** y quita sus routers de contenedores. Un contenedor del manifiesto que está detenido se reanuda en el siguiente deploy.

## Schedules (solo validación)

`schedules: [{name, cron, call: lambda:<name> | http: <path>}]` se valida (cron de 5 campos o `@daily`..., la lambda debe existir) pero **no se despliega**: la plataforma todavía no tiene tareas recurrentes. El plan muestra cada schedule como `skip`.

## Ejemplos

El directorio `examples/` del repositorio de `hola` (próximamente) tiene tres proyectos completos:

- `secuenciador`: una página estática, dos lambdas (`POST /api/patterns`, `GET /api/patterns/{id}`) y una base de datos con un índice; las lambdas reciben el id de la base de datos con `${db.main}`.
- `calculadora`: una página estática y una lambda (`POST /api/calc`).
- `tablon`: una página estática, una lambda que lee `config` y `${bucket.tablon-adjuntos}`, un bucket extra y un contenedor Go (`build: notas/`, en `/notas`) con `config`, `env` y el secreto `ADMIN_TOKEN`.
