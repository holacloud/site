# The hola.yaml manifest

`hola.yaml`, at the root of your application's repository, describes everything the project needs. `hola deploy` makes an environment match it.

```yaml
project: secuenciador                 # logical name (required)

environments:                         # at least one
  staging: { project_id: project-... }
  prod:    { project_id: project-... } # domain: hola.cloud by default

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

config:                               # NON secret configuration, versioned in git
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

Each environment is a separate project (`project_id`) and, optionally, another installation of the platform (`domain`, `hola.cloud` by default). The environment of a command is `--env <name>`, else `HOLA_ENV`, else the only one of the manifest. `dev`, when the manifest does not declare it, is the local cloud of [hola dev](/docs/cli/local-cloud/).

The API key in use must belong to the environment's project: otherwise the command fails with `project_mismatch`, so a wrong key never deploys to another project.

## Static website

`static` uploads `dir` to a bucket of the project and serves it with a `static` router at `path` (see [Routing and static sites](/docs/platform/routing/)). Only the files that changed are uploaded (size and SHA-256). The content type comes from the extension. Files whose name starts with `.` are not published, except `.well-known`.

## Lambdas

Each lambda has a `name`, a `method`, a `path`, a `file` and optionally a `language`. They are created or updated by name. `hola` routes the literal prefix of each lambda path to the project's lambdas (`/api/patterns/{id}` → `/api/patterns`).

### Placeholders in lambda code

At deploy time, the code of each lambda is filled in with the ids of the environment:

| Placeholder | Value |
|---|---|
| `${db.<name>}` | Id of the database `<name>` in the environment |
| `${bucket.<name>}` | Id of the bucket `<name>` (`static.bucket` or `buckets`) |
| `${env}` | Name of the environment |
| `${config.<KEY>}` | Value of `KEY` in `config` (not secret) |

```javascript
var DB = "${db.main}";
hola.fetch("inceptiondb", "/v1/databases/" + DB + "/collections/patterns:insert", {...});
```

Only those namespaces are placeholders: JavaScript template literals (`` `${name}` ``) are left alone, but `` `${config.x}` `` is a placeholder (write `$${config.x}` if it is JavaScript). An unknown name (`${db.other}`) is an error of `hola validate`. To write the literal text `${db.main}`, use `$${db.main}`.

## Databases

Databases, collections and indexes are created when missing. An index whose definition changes is deleted and created again. Index types: `map` (one `field`, the default), `btree` (`fields`, `unique`, `sparse`) and `fts` (word search on one `field`).

## Buckets

`buckets: [uploads, ...]` creates Files buckets besides the one of `static` (`${bucket.uploads}` gives its id in lambda code). With the `buckets` key present (even `buckets: []`), the project's other buckets are orphans. `--prune` only deletes the empty ones: a bucket with files stays an orphan (`no_prune: true` in the plan) and has to be emptied in the console. Without the `buckets` key, buckets other than the one of `static` are not touched.

## Configuration and secrets

- `config: {KEY: value}` are **non secret** values, versioned in git. They reach every container as environment variables (the container's `env` overrides them) and the lambdas as `${config.KEY}` placeholders. Lambdas have no environment variables: the value is written into the code at deploy time, so it must never be a secret.
- `secrets: [NAME]` declares **only the names**. The values are never in `hola.yaml`, in the plan or in any output; they are stored on the platform with `hola secrets set NAME` (see [Commands](/docs/cli/commands/)). Run keeps them per container and injects them as environment variables in the next deployment.
- The plan shows each secret as `noop` (present) or `missing`; `hola deploy` refuses to deploy a container that lacks a secret (`missing_secrets`) and changes nothing. Changing a secret redeploys the container.
- Secrets are for containers only: lambdas have no secrets. Valid names have letters, digits and `_`; `HOLA_*` is reserved (Run sets those), and a name cannot be both in `config`/`env` and in `secrets`.

## Containers

Each container is a Run service, the repository `<project-id>/<name>` of its registry. Its image comes from **one** of:

- `build: dir/`: a local `docker build` of the directory (with its `Dockerfile`). The tag is `build-<hash>` of the context, so without changes there is no build and no upload.
- `image: ref`: a Docker image (pulled if it is not local). The tag is `img-<hash of the reference>`: a mutable tag (`latest`) whose content changes is **not** detected; use versions or digests.
- `tag: v3`: a tag already in the project registry (no Docker needed). It is what `hola pull` writes, and it is how you go back to a previous version.

On deploy, `hola` stores the configuration (`port`, `cpu`, `memory`, `env` = `config` + `env`; other Run settings such as volumes are kept) and, when the tag changes, uploads the image to `run.hola.cloud` with the project API key, without `docker push` or `docker login`. Then it waits until the deployment is running, or fails with `deploy_failed` (`hola logs --source run` shows the container output). Uploading needs Docker 25 or later.

With `path`, the container is served at that path with a `container` router (see [Routing](/docs/platform/routing/)). Without `path` it is not routed, for example a worker. Container paths must differ from the static path and from the lambda prefixes.

With the `containers` key present (even `[]`), the project's other Run services are orphans. Run has no API to delete services, so `--prune` **stops** them and removes their container routers. A stopped container of the manifest is resumed on the next deploy.

## Schedules (validation only)

`schedules: [{name, cron, call: lambda:<name> | http: <path>}]` is validated (5-field cron or `@daily`..., the lambda must exist) but **not deployed**: the platform has no recurring tasks yet. The plan shows each schedule as `skip`.

## Examples

The `examples/` directory of the `hola` repository (coming soon) has three complete projects:

- `secuenciador`: a static page, two lambdas (`POST /api/patterns`, `GET /api/patterns/{id}`) and a database with an index; the lambdas receive the database id with `${db.main}`.
- `calculadora`: a static page and one lambda (`POST /api/calc`).
- `tablon`: a static page, a lambda that reads `config` and `${bucket.tablon-adjuntos}`, an extra bucket and a Go container (`build: notas/`, at `/notas`) with `config`, `env` and the secret `ADMIN_TOKEN`.
