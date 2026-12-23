# Despliega tu primera app (starter)

Esta guía despliega [hola-starter](https://github.com/holacloud/hola-starter), una aplicación pequeña pero completa que usa todos los servicios que despliega la CLI `hola`, en un proyecto tuyo, paso a paso. Después despliega el mismo repositorio, sin cambios, en un segundo proyecto. Lleva unos 15 minutos.

## Qué obtienes

Un repositorio con un `hola.yaml` y el código al que apunta:

| Servicio | En el repositorio | Qué hace |
|---|---|---|
| Web estática (Files + Glue) | `public/` | La página, servida en `/` del host del proyecto desde el bucket `site` |
| Lambdas | `api/*.js` | 7 funciones JavaScript bajo `/api/` |
| Base de datos (InceptionDB) | `databases.main` | La colección `messages`, con un índice `map` y un índice `btree` por fecha |
| Bucket (Files) | `buckets: [exports]` | `POST /api/exports` copia allí los mensajes en un fichero JSON |
| Contenedor (Run) | `svc/` | Un servicio HTTP en Go construido desde su `Dockerfile`, servido en `/svc/` |
| Configuración del proyecto (Glue) | `config:` | `WELCOME`, `APP_NAME`: `hola.config()` en las lambdas, variables de entorno en el contenedor |
| Secretos del proyecto (Glue) | `secrets: [ADMIN_TOKEN]` | Protege `DELETE /api/messages`; `hola.secret()` en las lambdas, una variable de entorno en el contenedor |
| Logs del proyecto (InstantLogs) | `console.log(...)` | Se leen con `hola logs` |
| Login de tus usuarios (Glue) | `public/app.js` | `/auth/login`, `/auth/me`, `/auth/logout`, y `auth()` en las lambdas |

El `hola.yaml` del starter no tiene ids de proyecto ni hosts:

```yaml
project: hola-starter

environments:
  app: {}                       # the project of your API key (hola login)

static: { dir: public/, path: /, bucket: site }

lambdas:
  - { name: info,            method: GET,    path: /api/info,     file: api/info.js }
  - { name: messages-list,   method: GET,    path: /api/messages, file: api/messages-list.js }
  - { name: messages-create, method: POST,   path: /api/messages, file: api/messages-create.js }
  # ... 4 more

databases:
  main:
    collections:
      messages:
        indexes:
          - { name: by-id,   field: id, type: map }
          - { name: by-date, type: btree, fields: [created_at] }

buckets: [exports]

config:
  APP_NAME: hola starter
  WELCOME: Hello from hola.cloud!
  MAX_MESSAGES: "50"

secrets: [ADMIN_TOKEN]

containers:
  - { name: svc, build: svc/, port: 8080, path: /svc, cpu: 0.25, memory: 64Mi }
```

Un entorno sin `project_id` despliega en el proyecto de la API key que se use. Eso es lo que permite que una misma copia del repositorio despliegue en tantos proyectos como quieras.

No incluido: **schedules**. `hola.yaml` acepta una sección `schedules:`, pero la plataforma todavía no tiene cron, así que `hola plan` lista los schedules como `skip` y no los despliega.

## Requisitos

- Una cuenta de HolaCloud: inicia sesión en la [consola](https://console.hola.cloud/).
- **Git**.
- **Docker 25 o posterior**, en marcha. `hola deploy` construye la imagen de `svc/` en tu máquina y la sube él mismo al registry del proyecto: sin `docker login` ni `docker push`.
- **Go 1.26 o posterior** para instalar la CLI.
- Opcional, para los tests unitarios: **Node.js 20** o posterior.

## 1. Instala hola

```sh
go install github.com/holacloud/hola/cmd/hola@latest
hola version
```

Consulta [CLI hola](/es/docs/cli/) para otras formas de instalarla.

## 2. Clona el starter

```sh
git clone https://github.com/holacloud/hola-starter
cd hola-starter
make check        # hola validate + the unit tests of the lambdas and the container
```

`make check` funciona sin conexión. Sin Node.js o Go se salta esos tests.

## 3. Crea un proyecto y una API key

1. En la [consola](https://console.hola.cloud/), pulsa **Nuevo proyecto** y dale un nombre, por ejemplo `starter`. Un proyecto nuevo recibe un host gratuito (como `bright-otter.holacloud.app`) y tiene activado el login de usuarios.
2. Crea una **API key del proyecto**: abre la página **Projects API** del proyecto ([projects.hola.cloud](https://projects.hola.cloud/)), después **API Keys** y **Generate API Key**. Copia la key y el secret: **el secret solo se muestra una vez**.

La key actúa solo sobre ese proyecto. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

## 4. Inicia sesión

```sh
hola login            # pide la API key y el secreto (el secreto sin eco)
                      # otra instalación: hola login --domain <dominio>
hola whoami           # project-... on hola.cloud (apikey, key from file)
```

`hola login` comprueba la key y la guarda en `~/.config/hola/credentials.json` (permisos 0600). Nunca la subas a git. En CI, usa en su lugar las variables `HOLA_API_KEY` y `HOLA_API_SECRET`.

## 5. Guarda el secreto

La app necesita un secreto, `ADMIN_TOKEN`. `hola.yaml` solo tiene su nombre; el valor lo guardas tú:

```sh
cp .env.example .env              # .env is git-ignored
$EDITOR .env                      # ADMIN_TOKEN=<a long random value>
make secrets                      # = hola secrets set ADMIN_TOKEN --from-env ADMIN_TOKEN
hola secrets list                 # ADMIN_TOKEN  present
```

O escríbelo, sin fichero `.env`: `hola secrets set ADMIN_TOKEN` lee el valor del terminal sin eco.

Glue guarda los secretos de cada proyecto cifrados y **de solo escritura**: ninguna API los devuelve y nunca aparecen en el plan ni en ninguna salida. Mientras el secreto no tenga valor, `hola plan` lo muestra como `* secret ADMIN_TOKEN (no value)` y `hola deploy` se niega a ejecutarse (`missing_secrets`).

## 6. Plan y deploy

```sh
hola plan
```

```text
Plan for app: project-... on hola.cloud
  + database   main
  + collection main/messages
  + index      main/messages/by-id  (map on id)
  + index      main/messages/by-date  (btree on created_at)
  + bucket     site
  + file       app.js  (4056 bytes)
  + file       index.html  (2376 bytes)
  + file       style.css  (1376 bytes)
  + bucket     exports
  + config     APP_NAME
  + config     MAX_MESSAGES
  + config     WELCOME
  + lambda     info  (GET /api/info)
  ...
  + container  svc  (build svc/, at /svc (build-...))
  ~ routers    routers  (... static / ...; lambda /api/exports,/api/info,/api/messages ...; container /svc ...)
20 to create, 1 to update, 0 to delete, 1 unchanged, 0 orphans
```

**Comprueba la primera línea**: es el proyecto en el que vas a desplegar. Después:

```sh
hola deploy           # asks for confirmation; --yes skips it
hola plan             # must say: 0 to create, 0 to update, 0 to delete
```

`hola deploy` lo crea todo en orden (bases de datos, buckets y ficheros, configuración, lambdas, el contenedor y, por último, los routers de los hosts del proyecto) y espera a que el contenedor esté en marcha. Un segundo `hola deploy` no cambia nada.

## 7. Abre la app y comprueba cada servicio

```sh
hola open             # https://<your host>/
scripts/smoke.sh      # checks every service with curl: PASS=13 FAIL=0
```

La página tiene una tabla con una comprobación en vivo por servicio, un tablón de mensajes, las exportaciones y la respuesta del contenedor. Para comprobarlos a mano:

```sh
URL=$(hola open); URL=${URL%/}
curl $URL/api/info                 # lambda: config, "admin_token_set": true, your user
curl -X POST -H 'Content-Type: application/json' -d '{"text":"hi"}' $URL/api/messages   # database insert
curl $URL/api/messages             # database query with the btree index, newest first
curl -X POST $URL/api/exports      # writes a JSON file to the bucket exports
curl $URL/api/exports              # lists the bucket
curl $URL/svc/                     # the container: config, secret set, project id
curl $URL/auth/me                  # Glue's login of your users
```

Qué hace cada parte:

- **Las lambdas** llaman a los servicios del propio proyecto con `hola.fetch("inceptiondb", ...)` y `hola.fetch("files", ...)`: la plataforma les da una credencial del proyecto, así que no hay API keys en el código. `${db.main}` y `${bucket.exports}` se sustituyen por los ids al desplegar. Consulta [Runtime JavaScript](/es/docs/lambda/v1/runtime/).
- **El contenedor** recibe la configuración y los secretos del proyecto como variables de entorno, además de `PORT`, `HOLA_PROJECT_ID` y las demás variables de Run. Glue le enruta `/svc/...`.
- **Login de tus usuarios**: pulsa **Log in** en la página (`/auth/login?return_to=/`). Glue mantiene la sesión en el host de tu proyecto; `/auth/me` devuelve el usuario y las lambdas lo ven con `auth()`, así que los mensajes nuevos se firman con el nick del usuario. `/auth/logout` cierra la sesión.

## 8. Cambia la configuración y el secreto

La configuración no es secreta: vive en `hola.yaml`. Cambia `WELCOME` y mira el plan:

```sh
hola plan
#   ~ config     WELCOME  (value changed)
#   ~ container  svc  (env ~WELCOME)
hola deploy
```

Las lambdas ven el valor nuevo en 30 segundos (`hola.config()` lo guarda en caché), sin redesplegar las lambdas; el contenedor se redespliega con el entorno nuevo.

Para rotar el secreto, guárdalo otra vez: `hola secrets set ADMIN_TOKEN`. Las lambdas leen el valor nuevo en 30 segundos; el contenedor lo recibe en su siguiente `hola deploy`.

```sh
curl -X DELETE -H "Authorization: Bearer $ADMIN_TOKEN" $URL/api/messages    # {"deleted": n}
curl -X DELETE -H "Authorization: Bearer wrong" $URL/api/messages           # 401
```

Nunca escribas secretos en `config:`, en el código ni en una línea de log. Los valores que una lambda lee con `hola.secret()` aparecen como `[secret]` en sus logs.

## 9. Lee los logs

```sh
hola logs                      # the last 100 events of the project
hola logs -f                   # follow
hola logs --source lambda      # console.log / console.error of the lambdas
hola logs --source run         # output of the container
hola logs --source glue        # access log of the project's hosts
```

```text
2026-12-20T13:18:07.862Z info  lambda [ca82f911] message cd24b5a8-... created by anonymous
2026-12-20T13:18:21.228Z warn  lambda [20de07d3] clear refused: wrong admin token
2026-12-20T13:18:57.871Z info  run    [ed2ff008] svc: GET / request req-9a1cf9ba... (1 served)
2026-12-20T13:18:15.241Z info  glue   POST bright-otter.holacloud.app /api/messages 201 127B 1.72ms
```

Consulta [Logs del proyecto](/es/docs/plataforma/logs-del-proyecto/).

## 10. Despliega el mismo repositorio en un segundo proyecto

Crea otro proyecto y su API key (paso 3). Después, en la misma copia del repositorio y sin cambiar ningún fichero:

```sh
hola login                     # the key of the second project: it becomes the default
hola secrets set ADMIN_TOKEN   # secrets are per project
hola deploy
hola open                      # another host, with its own database, buckets and container
```

`hola login` conserva las keys de todos los proyectos en los que inicias sesión. `HOLA_PROJECT_ID` elige uno sin volver a iniciar sesión:

```sh
HOLA_PROJECT_ID=project-<first> hola plan
HOLA_PROJECT_ID=project-<second> hola logs -f
```

Con `HOLA_PROJECT_ID` (o un `project_id` en `hola.yaml`), una key de otro proyecto falla con `project_mismatch` en lugar de desplegar allí.

Para dar nombres fijos a los proyectos, añade entornos con sus ids en tu copia del repositorio y elige uno con `--env`:

```yaml
environments:
  app: {}
  prod:    { project_id: project-... }
  staging: { project_id: project-..., domain: fulldump.net }   # another installation of the platform
```

```sh
hola deploy --env prod
```

En CI, pasa la key en variables: `HOLA_API_KEY=... HOLA_API_SECRET=... hola deploy --yes`.

## 11. Desarrolla en local con hola dev

[hola dev](/es/docs/cli/nube-local/) ejecuta HolaCloud en tu máquina (Glue, InceptionDB, InstantLogs, Lambda y Files), despliega en ella el starter y vuelve a desplegar cada vez que guardas un fichero:

```sh
HOLA_SRC=<checkout of the platform> hola dev install    # once: builds the platform binaries
hola dev                                                # http://hola-starter.localhost:18000/
```

En otro terminal:

```sh
hola secrets set ADMIN_TOKEN --env dev
hola deploy --env dev          # deploys again now that the secret has a value
hola logs --env dev -f
NO_CONTAINER=1 scripts/smoke.sh http://hola-starter.localhost:18000/
```

- `hola dev` todavía no ejecuta contenedores: el plan lista `svc` como `skip` y `/svc/` responde 404 en local. Todo lo demás funciona.
- **Log in** usa el login de desarrollo (`/auth/fake-login`).
- Edita `api/info.js` y guarda: `hola dev` redespliega solo esa lambda en unos milisegundos.
- Los datos locales viven en `.hola/dev/` (ignorado por git); `make clean` los reinicia.

## Solución de problemas

| Síntoma | Solución |
|---|---|
| `missing_credentials` | `hola login`, o define `HOLA_API_KEY` y `HOLA_API_SECRET`. Una key de otra instalación necesita su dominio: `hola login --domain <dominio>` y `domain: <dominio>` en el entorno |
| `project_mismatch` | La key es de otro proyecto distinto de `HOLA_PROJECT_ID` o `project_id`: compruébalo con `hola whoami` |
| `missing_secrets` | `hola secrets set ADMIN_TOKEN` y vuelve a desplegar |
| `docker_not_found`, `docker_failed` | Arranca Docker (25 o posterior); el error incluye la salida de docker |
| `deploy_failed` | El contenedor terminó o no respondió: `hola logs --source run`, corrige `svc/` y vuelve a desplegar |
| Una fila de la página dice `failed` | `hola logs --source lambda`, y `hola plan` no debe mostrar cambios |
| `/api/...` responde `404` `lambda_not_found` | Ninguna lambda sirve esa ruta (una errata, aún no desplegada, o borrada): `hola plan` |
| `/api/...` responde `500` `lambda_error` | La lambda lanzó una excepción: `hola logs --request-id <request_id>` |
| `app_mismatch` | El proyecto tiene otra app: comprueba el proyecto y la key. Para reemplazarla a propósito, `hola deploy --replace-app <su nombre>` |
| `secrets_disabled`, `secrets_unavailable` | La instalación de la plataforma no tiene clave para los secretos: avisa a quien la opera |
| `hola plan` muestra cambios que no has hecho | Alguien cambió el proyecto a mano (consola o API): `hola deploy` lo deja como dice `hola.yaml` |

## Limpieza

1. Borra lo que creó el starter: las lambdas, la base de datos (y sus datos), la configuración, los secretos y el bucket vacío, y para el contenedor. `scripts/teardown.yaml` es un proyecto vacío; con `--prune`, `hola` borra todo lo que no está en él:

   ```sh
   hola plan   -m scripts/teardown.yaml --prune      # read it!
   hola deploy -m scripts/teardown.yaml --prune
   ```

   **`--prune` borra todo lo del proyecto que no está en el manifiesto**, también lo que no creó el starter: úsalo solo en un proyecto hecho para el starter. El bucket `site` se conserva porque tiene ficheros (hola solo borra buckets vacíos), y la imagen del contenedor se queda en el registry.
2. Borra el proyecto en la consola. Su host deja de responder al momento.
3. Olvida su key: `hola logout --project-id project-...`.

## Siguientes pasos

- [El manifiesto hola.yaml](/es/docs/cli/manifiesto/): todas las secciones, para adaptar el starter a tu app.
- [Runtime JavaScript](/es/docs/lambda/v1/runtime/): todo lo que puede hacer una lambda.
- [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/): dominios propios y routers.
- [Agentes de IA y MCP](/es/docs/cli/agentes-ia/): el starter tiene un `AGENTS.md` para agentes de programación.
