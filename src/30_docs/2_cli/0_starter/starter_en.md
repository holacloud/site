# Deploy your first app (starter)

This guide deploys [hola-starter](https://github.com/holacloud/hola-starter), a small but complete application that uses every service the `hola` CLI deploys, to a project of yours, step by step. Then it deploys the same repository, unchanged, to a second project. It takes about 15 minutes.

## What you get

One repository with one `hola.yaml` and the code it points to:

| Service | In the repository | What it does |
|---|---|---|
| Static website (Files + Glue) | `public/` | The page, served at `/` of the project's host from the bucket `site` |
| Lambdas | `api/*.js` | 7 JavaScript functions under `/api/` |
| Database (InceptionDB) | `databases.main` | The collection `messages`, with a `map` index and a `btree` index by date |
| Bucket (Files) | `buckets: [exports]` | `POST /api/exports` copies the messages to a JSON file there |
| Container (Run) | `svc/` | A Go HTTP service built from its `Dockerfile`, served at `/svc/` |
| Project configuration (Glue) | `config:` | `WELCOME`, `APP_NAME`: `hola.config()` in lambdas, environment variables in the container |
| Project secrets (Glue) | `secrets: [ADMIN_TOKEN]` | Protects `DELETE /api/messages`; `hola.secret()` in lambdas, an environment variable in the container |
| Project logs (InstantLogs) | `console.log(...)` | Read them with `hola logs` |
| Login of your users (Glue) | `public/app.js` | `/auth/login`, `/auth/me`, `/auth/logout`, and `auth()` in lambdas |

The `hola.yaml` of the starter has no project ids and no hosts:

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

An environment without `project_id` deploys to the project of the API key in use. That is what lets one checkout deploy to any number of projects.

Not included: **schedules**. `hola.yaml` accepts a `schedules:` section, but the platform has no cron yet, so `hola plan` lists schedules as `skip` and does not deploy them.

## Prerequisites

- A HolaCloud account: log in to the [console](https://console.hola.cloud/).
- **Git**.
- **Docker 25 or later**, running. `hola deploy` builds the image of `svc/` on your machine and uploads it to the project registry itself: no `docker login`, no `docker push`.
- **Go 1.26 or later** to install the CLI.
- Optional, for the unit tests: **Node.js 20** or later.

## 1. Install hola

```sh
go install github.com/holacloud/hola/cmd/hola@latest
hola version
```

See [hola CLI](/docs/cli/) for other ways to install it.

## 2. Clone the starter

```sh
git clone https://github.com/holacloud/hola-starter
cd hola-starter
make check        # hola validate + the unit tests of the lambdas and the container
```

`make check` works offline. Without Node.js or Go it skips those tests.

## 3. Create a project and an API key

1. In the [console](https://console.hola.cloud/), click **New project** and give it a name, such as `starter`. A new project gets a free host (such as `bright-otter.holacloud.app`) and has the login of users enabled.
2. Create an **API key of the project**: open the project's **Projects API** page ([projects.hola.cloud](https://projects.hola.cloud/)), then **API Keys** and **Generate API Key**. Copy the key and the secret: **the secret is shown only once**.

The key acts on that project only. See [Projects, API keys and identity](/docs/platform/identity/).

## 4. Log in

```sh
hola login            # asks for the API key and the secret (the secret without echo)
                      # another installation: hola login --domain <domain>
hola whoami           # project-... on hola.cloud (apikey, key from file)
```

`hola login` checks the key and stores it in `~/.config/hola/credentials.json` (permissions 0600). Never commit it. In CI, use the variables `HOLA_API_KEY` and `HOLA_API_SECRET` instead.

## 5. Store the secret

The app needs one secret, `ADMIN_TOKEN`. `hola.yaml` only has its name; you store the value:

```sh
cp .env.example .env              # .env is git-ignored
$EDITOR .env                      # ADMIN_TOKEN=<a long random value>
make secrets                      # = hola secrets set ADMIN_TOKEN --from-env ADMIN_TOKEN
hola secrets list                 # ADMIN_TOKEN  present
```

Or type it, without a `.env` file: `hola secrets set ADMIN_TOKEN` reads the value from the terminal without echo.

Glue keeps the secrets of each project encrypted and **write-only**: no API returns them, and they never appear in the plan or in any output. Until the secret has a value, `hola plan` shows it as `* secret ADMIN_TOKEN (no value)` and `hola deploy` refuses to run (`missing_secrets`).

## 6. Plan and deploy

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

**Check the first line**: it is the project you are deploying to. Then:

```sh
hola deploy           # asks for confirmation; --yes skips it
hola plan             # must say: 0 to create, 0 to update, 0 to delete
```

`hola deploy` creates everything in order (databases, buckets and files, config, lambdas, the container, and finally the routers of the project's hosts) and waits until the container runs. A second `hola deploy` changes nothing.

## 7. Open the app and check each service

```sh
hola open             # https://<your host>/
scripts/smoke.sh      # checks every service with curl: PASS=13 FAIL=0
```

The page has a table with one live check per service, a message board, the exports and the answer of the container. To check them by hand:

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

What each part does:

- **Lambdas** call the project's own services with `hola.fetch("inceptiondb", ...)` and `hola.fetch("files", ...)`: the platform gives them a credential of the project, so there are no API keys in the code. `${db.main}` and `${bucket.exports}` are replaced with the ids at deploy time. See [JavaScript runtime](/docs/lambda/v1/runtime/).
- **The container** gets the project configuration and secrets as environment variables, plus `PORT`, `HOLA_PROJECT_ID` and the other variables of Run. Glue routes `/svc/...` to it.
- **Login of your users**: click **Log in** on the page (`/auth/login?return_to=/`). Glue keeps the session on your project's host; `/auth/me` returns the user and lambdas see it with `auth()`, so new messages are signed with the user's nick. `/auth/logout` closes the session.

## 8. Change the configuration and the secret

The configuration is not secret: it lives in `hola.yaml`. Change `WELCOME` and look at the plan:

```sh
hola plan
#   ~ config     WELCOME  (value changed)
#   ~ container  svc  (env ~WELCOME)
hola deploy
```

Lambdas see the new value within 30 seconds (`hola.config()` caches it), with no redeploy of the lambdas; the container is redeployed with the new environment.

To rotate the secret, store it again: `hola secrets set ADMIN_TOKEN`. Lambdas read the new value within 30 seconds; the container gets it at its next `hola deploy`.

```sh
curl -X DELETE -H "Authorization: Bearer $ADMIN_TOKEN" $URL/api/messages    # {"deleted": n}
curl -X DELETE -H "Authorization: Bearer wrong" $URL/api/messages           # 401
```

Never write secrets in `config:`, in the code or in a log line. Values that a lambda reads with `hola.secret()` appear as `[secret]` in its logs.

## 9. Read the logs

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

See [Project logs](/docs/platform/project-logs/).

## 10. Deploy the same repository to a second project

Create another project and its API key (step 3). Then, in the same checkout, without changing any file:

```sh
hola login                     # the key of the second project: it becomes the default
hola secrets set ADMIN_TOKEN   # secrets are per project
hola deploy
hola open                      # another host, with its own database, buckets and container
```

`hola login` keeps the keys of every project you log in to. `HOLA_PROJECT_ID` chooses one without logging in again:

```sh
HOLA_PROJECT_ID=project-<first> hola plan
HOLA_PROJECT_ID=project-<second> hola logs -f
```

With `HOLA_PROJECT_ID` (or a `project_id` in `hola.yaml`), a key of another project fails with `project_mismatch` instead of deploying there.

To give projects fixed names, add environments with their ids in your copy of the repository and choose one with `--env`:

```yaml
environments:
  app: {}
  prod:    { project_id: project-... }
  staging: { project_id: project-..., domain: fulldump.net }   # another installation of the platform
```

```sh
hola deploy --env prod
```

In CI, pass the key in variables: `HOLA_API_KEY=... HOLA_API_SECRET=... hola deploy --yes`.

## 11. Develop locally with hola dev

[hola dev](/docs/cli/local-cloud/) runs HolaCloud on your machine (Glue, InceptionDB, InstantLogs, Lambda and Files), deploys the starter to it and redeploys every time you save a file:

```sh
HOLA_SRC=<checkout of the platform> hola dev install    # once: builds the platform binaries
hola dev                                                # http://hola-starter.localhost:18000/
```

In another terminal:

```sh
hola secrets set ADMIN_TOKEN --env dev
hola deploy --env dev          # deploys again now that the secret has a value
hola logs --env dev -f
NO_CONTAINER=1 scripts/smoke.sh http://hola-starter.localhost:18000/
```

- `hola dev` does not run containers yet: the plan lists `svc` as `skip`, and `/svc/` answers 404 locally. Everything else works.
- **Log in** uses the development login (`/auth/fake-login`).
- Edit `api/info.js` and save: `hola dev` redeploys only that lambda in a few milliseconds.
- The local data lives in `.hola/dev/` (git-ignored); `make clean` resets it.

## Troubleshooting

| Symptom | Fix |
|---|---|
| `missing_credentials` | `hola login`, or set `HOLA_API_KEY` and `HOLA_API_SECRET`. A key of another installation needs its domain: `hola login --domain <domain>` and `domain: <domain>` in the environment |
| `project_mismatch` | The key is of another project than `HOLA_PROJECT_ID` or `project_id`: check with `hola whoami` |
| `missing_secrets` | `hola secrets set ADMIN_TOKEN`, then deploy again |
| `docker_not_found`, `docker_failed` | Start Docker (25 or later); the error has the output of docker |
| `deploy_failed` | The container exited or did not answer: `hola logs --source run`, fix `svc/`, deploy again |
| A row of the page says `failed` | `hola logs --source lambda`, and `hola plan` must show no changes |
| `/api/...` answers `404` `lambda_not_found` | No lambda serves that path (a typo, not deployed yet, or deleted): `hola plan` |
| `/api/...` answers `500` `lambda_error` | The lambda threw an exception: `hola logs --request-id <request_id>` |
| `app_mismatch` | The project has another app: check the project and the key. To replace that app on purpose, `hola deploy --replace-app <its name>` |
| `secrets_disabled`, `secrets_unavailable` | The installation of the platform has no key for secrets: tell its operator |
| `hola plan` shows changes you did not make | Someone changed the project by hand (console or API): `hola deploy` puts it back as `hola.yaml` says |

## Clean up

1. Delete what the starter created: the lambdas, the database (and its data), the configuration, the secrets and the empty bucket, and stop the container. `scripts/teardown.yaml` is an empty project; with `--prune`, `hola` deletes everything that is not in it:

   ```sh
   hola plan   -m scripts/teardown.yaml --prune      # read it!
   hola deploy -m scripts/teardown.yaml --prune
   ```

   **`--prune` deletes everything of the project that is not in the manifest**, also what the starter did not create: use it only on a project made for the starter. The bucket `site` is kept because it has files (hola only deletes empty buckets), and the container image stays in the registry.
2. Delete the project in the console. Its host stops answering at once.
3. Forget its key: `hola logout --project-id project-...`.

## Next steps

- [The hola.yaml manifest](/docs/cli/manifest/): every section, to adapt the starter to your app.
- [JavaScript runtime](/docs/lambda/v1/runtime/): everything a lambda can do.
- [Routing and static sites](/docs/platform/routing/): custom domains and routers.
- [AI agents and MCP](/docs/cli/ai-agents/): the starter has an `AGENTS.md` for coding agents.
