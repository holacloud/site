# The hola.yaml manifest

`hola.yaml`, at the root of your application's repository, describes everything the project needs. `hola deploy` makes an environment match it.

```yaml
project: secuenciador                 # logical name (required)

environments:                         # at least one
  staging: { project_id: project-... }
  prod:    { project_id: project-... } # domain: hola.cloud by default
  # app: {}                           # no project_id: the project of the API key

static:                               # static website served from a bucket
  dir: public/                        # local directory (required)
  path: /                             # where it is served (default /)
  spa: false                          # true: unknown paths serve the index
  bucket: site                        # bucket name (created if missing; default site)
  index: index.html                   # index document (default index.html)

lambdas:
  - { name: save, method: POST, path: /api/patterns, file: api/save.js }
  - { name: load, method: GET, path: "/api/patterns/{id}", file: api/load.js }
  # language: javascript (default) | static-html | static-css | static-js

databases:
  main:                               # database name
    collections:
      patterns:
        indexes:
          - { name: by-id, field: id, type: map }       # map (default) | fts: field
          - { name: by-date, type: btree, fields: [created_at], unique: false, sparse: false }

buckets: [uploads]                    # buckets besides the one of static
queues: [jobs]                        # Queues queues
kv: [sessions]                        # KVNode collections

config:                               # NON secret project configuration, versioned in git
  GREETING: hola
  MODE: prod

secrets: [API_TOKEN]                  # names only: hola secrets set API_TOKEN

containers:                           # Run services (Docker)
  - name: api                         # repository <project-id>/api of the Run registry
    build: svc/                       # docker build of this directory...
    # image: nginx:1.27               # ...or a Docker image...
    # tag: v3                         # ...or a tag already in the project registry
    port: 8080                        # internal port (default 8080)
    path: /svc                        # Glue container router (optional)
    env: { MODE: dev }                # added to config (and overrides it)
    cpu: 0.5                          # default 0.5
    memory: 512Mi                     # default 512Mi (Ki/Mi/Gi, K/M/G or bytes)

schedules:                            # ONLY validated (the platform has no cron yet)
  - { name: nightly, cron: "0 3 * * *", call: "lambda:save" }   # or http: /path
```

Notes:

- Quote paths with `{...}` inside inline maps: `path: "/api/patterns/{id}"` (YAML syntax).
- Relative paths (`file`, `static.dir`, `build`) start at the directory of `hola.yaml`.
- **Unknown keys**: at the top level they are a *warning*, so manifests with future sections still work with an older CLI; inside a known section they are an *error* with the line number (typos such as `methd`).
- Resources are identified by name: a database by its key, a collection, an index, a bucket by `static.bucket` or `buckets`, a lambda by `name` and a container by `name` (the Run service `<project-id>/<name>`).
- Lambdas must not live under the static path: with `static.path: /`, put them under a prefix such as `/api/`.

## Environments

Each environment is a project (`project_id`) and, optionally, another installation of the platform (`domain`, `hola.cloud` by default). The environment of a command is `--env <name>`, else `HOLA_ENV`, else the only one of the manifest. `dev`, when the manifest does not declare it, is the local cloud of [hola dev](/docs/cli/local-cloud/).

With a `project_id`, the API key in use must belong to that project: otherwise the command fails with `project_mismatch`, so a wrong key never deploys to another project.

### One repository, many projects

`project_id` is optional. An environment without it (`app: {}`) targets the project of `HOLA_PROJECT_ID` when that variable is set (with the key stored for it by `hola login`) and, otherwise, the project of `HOLA_API_KEY`, of the folder where you ran `hola login`, or of the last `hola login` for that domain. The same `hola.yaml`, without ids, then deploys to any project:

```sh
hola login                                # choose project 1: this folder uses it
hola deploy
hola login --browser                      # choose project 2: now it uses this one
hola deploy
HOLA_PROJECT_ID=project-<1> hola deploy   # back to project 1, with its stored key
```

`hola plan` and `hola deploy` print the target project on their first line, and in a terminal `deploy` asks for confirmation with its id. [Deploy your first app](/docs/cli/starter/) uses this to deploy one repository to two projects.

## Static website

`static` uploads `dir` to a bucket of the project and serves it with a `static` router at `path` (see [Routing and static sites](/docs/platform/routing/)). Only the files that changed are uploaded (size and SHA-256). The content type comes from the extension. Files whose name starts with `.` are not published, except `.well-known`.

`headers` adds response headers, errors included:

```yaml
static:
  dir: public/
  headers:
    X-Frame-Options: DENY
    Content-Security-Policy: "default-src 'self'; frame-ancestors 'none'"
```

When `headers` is present, the site has exactly those (`{}` removes them all); without it, the ones it already had are kept. Up to 32 headers and 8 KiB. `Set-Cookie`, `Content-Length`, `ETag` and others that belong to the platform are not accepted.

## Lambdas

Each lambda has a `name`, a `method`, a `path`, a `file` and optionally a `language`. They are created or updated by name. `hola` routes the literal prefix of each lambda path to the project's lambdas (`/api/patterns/{id}` → `/api/patterns`).

### Shared code

`include` puts other files before the code of the lambda, in order:

```yaml
lambdas:
  - { name: save, method: POST, path: /api/items, file: api/save.js, include: [lib/util.js] }
```

Everything becomes a single script: the functions of `lib/util.js` are used directly, without `import`, and a name declared with `let` or `const` cannot be repeated. For npm packages see [the runtime](/docs/lambda/v1/runtime/).

### Placeholders in lambda code

At deploy time, the code of each lambda is filled in with the ids of the environment:

| Placeholder | Value |
|---|---|
| `${db.<name>}` | Id of the database `<name>` in the environment |
| `${bucket.<name>}` | Id of the bucket `<name>` (`static.bucket` or `buckets`) |
| `${env}` | Name of the environment |
| `${config.<KEY>}` | Value of `KEY` in `config` (not secret; prefer `hola.config("KEY")`, read at run time) |

```javascript
var DB = "${db.main}";
hola.fetch("inceptiondb", "/v1/databases/" + DB + "/collections/patterns:insert", {...});
```

Only those namespaces are placeholders: JavaScript template literals (`` `${name}` ``) are left alone, but `` `${config.x}` `` is a placeholder (write `$${config.x}` if it is JavaScript). An unknown name (`${db.other}`) is an error of `hola validate`. To write the literal text `${db.main}`, use `$${db.main}`.

## Databases

Databases, collections and indexes are created when missing. An index whose definition changes is deleted and created again. Index types: `map` (one `field`, the default), `btree` (`fields`, `unique`, `sparse`) and `fts` (word search on one `field`).

## Buckets

`buckets: [uploads, ...]` creates Files buckets besides the one of `static` (`${bucket.uploads}` gives its id in lambda code). With the `buckets` key present (even `buckets: []`), the project's other buckets are orphans. `--prune` only deletes the empty ones: a bucket with files stays an orphan (`no_prune: true` in the plan) and has to be emptied in the console. Without the `buckets` key, buckets other than the one of `static` are not touched.

## Queues and KVNode

`queues: [jobs]` creates [Queues](/docs/queues/) queues and `kv: [sessions]` [KVNode](/docs/kvnode/) collections. With the key present, the ones that are not in it are orphans, and `--prune` only deletes the empty ones. Queues live in memory: after a restart of the service, the next deploy creates them again. `hola dev` does not run these services.

## Configuration and secrets

Both are **per project** and stored by Glue: one project's values never reach another project, so the same `hola.yaml` deployed to two projects can have two different secrets.

- `config: {KEY: value}` are **non secret** values, versioned in git. `hola deploy` stores them as the project configuration (plan `create`/`update`/`noop`; with the `config` key present, keys of the project that are not in it are orphans and `--prune` deletes them).
  - Lambdas read them at run time with `hola.config("KEY")` (see [JavaScript runtime](/docs/lambda/v1/runtime/)): a change reaches them within 30 seconds, without redeploying the lambdas.
  - Containers get them as environment variables (the container's `env` overrides them); a change redeploys the containers.
  - `${config.KEY}` still works in lambda code, but it writes the value into the code at deploy time.
- `secrets: [NAME]` declares **only the names**. The values are never in `hola.yaml`, in the plan or in any output: you store them with `hola secrets set NAME` (see [Commands](/docs/cli/commands/)). Glue keeps them encrypted (AES-256-GCM) and **write-only**: no API returns them.
  - Lambdas read them with `hola.secret("NAME")`; containers get them as environment variables at their next deployment.
  - The plan shows each secret as `noop` (present) or `missing`; while one is `missing`, `hola deploy` refuses to run (`missing_secrets`, exit code 2) and changes nothing. With the `secrets` key present, secrets of the project that are not in it are orphans.
- Names: `^[A-Z_][A-Z0-9_]{0,63}$` (`HOLA_*` is reserved for the platform); at most 200 entries of each kind, 32 KiB per value and 256 KiB per project.
- In containers, from highest to lowest precedence: the platform's `HOLA_*` variables, legacy per-container secrets of Run, project secrets, the container's `env`, project configuration.

## Containers

Each container is a Run service, the repository `<project-id>/<name>` of its registry. Its image comes from **one** of:

- `build: dir/`: a local `docker build` of the directory (with its `Dockerfile`). The tag is `build-<hash>` of the context, so without changes there is no build and no upload.
- `image: ref`: a Docker image (pulled if it is not local). The tag is `img-<hash of the reference>`: a mutable tag (`latest`) whose content changes is **not** detected; use versions or digests.
- `tag: v3`: a tag already in the project registry (no Docker needed). It is what `hola pull` writes, and it is how you go back to a previous version.

On deploy, `hola` stores the configuration (`port`, `cpu`, `memory`, `env` = `config` + `env`; other Run settings such as volumes are kept) and, when the tag changes, uploads the image to `run.hola.cloud` with the project API key, without `docker push` or `docker login`. Then it waits until the deployment is running, or fails with `deploy_failed` (`hola logs --source run` shows the container output). Uploading needs Docker 25 or later.

The values of `env` accept the placeholders of the lambdas (`${db.main}`, `${bucket.uploads}`, `${env}`, `${config.KEY}`), so a container does not have to look for its resources: `env: { DB_ID: "${db.main}" }`.

With `path`, the container is served at that path with a `container` router (see [Routing](/docs/platform/routing/)). Without `path` it is not routed, for example a worker. Container paths must differ from the static path and from the lambda prefixes.

With the `containers` key present (even `[]`), the project's other Run services are orphans. Run has no API to delete services, so `--prune` **stops** them and removes their container routers. A stopped container of the manifest is resumed on the next deploy.

## Schedules (validation only)

`schedules: [{name, cron, call: lambda:<name> | http: <path>}]` is validated (5-field cron or `@daily`..., the lambda must exist) but **not deployed**: the platform has no recurring tasks yet (the [Scheduler](/docs/scheduler/) is a queue of delayed one-off tasks). The plan shows each schedule as `skip`, which does not count as a change.

> **Schedules do not run.** `hola validate`, `hola plan` and `hola deploy` print a warning when `hola.yaml` has `schedules:`. Until the platform has a cron, call the lambda from an external one.

## Examples

[hola-starter](https://github.com/holacloud/hola-starter) uses every section but `schedules`; [Deploy your first app](/docs/cli/starter/) walks through it.

The `examples/` directory of the `hola` repository (coming soon) has three complete projects:

- `secuenciador`: a static page, two lambdas (`POST /api/patterns`, `GET /api/patterns/{id}`) and a database with an index; the lambdas receive the database id with `${db.main}`.
- `calculadora`: a static page and one lambda (`POST /api/calc`).
- `tablon`: a static page, a lambda that reads `config` and `${bucket.tablon-adjuntos}`, an extra bucket and a Go container (`build: notas/`, at `/notas`) with `config`, `env` and the secret `ADMIN_TOKEN`.
