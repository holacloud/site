# Commands

Common flags: `--json`, `--env <name>`, `-m <file>` (`hola.yaml` by default). `hola <command> -h` lists the flags of each command.

| Command | What it does |
|---|---|
| `hola init [--project n] [--env prod] [--project-id id] [--domain d] [--force]` | Writes a minimal `hola.yaml`. Without `--project-id` it uses the project of the stored API key, if any. It does not overwrite without `--force`. |
| `hola validate` | Checks the manifest, the files and the placeholders. `{"valid","errors","warnings"}` with `--json`. |
| `hola login [--domain d] [--api-key k] [--api-secret-stdin]` | Checks the key and stores it in `~/.config/hola/credentials.json` (permissions 0600), by domain and project. Without flags it asks for it when there is a terminal. |
| `hola logout [--domain d] [--project-id id]` | Deletes the stored keys. |
| `hola whoami` | The project and kind of credential the platform sees; warns (exit code 3) if the key is not of the environment's project. |
| `hola plan [--prune] [--skip-routers] [--verbose] [--exit-code]` | Reads the current state and shows the diff. With `--exit-code` it exits with 10 when there are changes. |
| `hola deploy [--prune] [--yes] [--skip-routers]` | Applies the plan. Idempotent. |
| `hola logs [-f] [--source lambda\|run\|glue] [--tail 100] [--since 10m] [--grep re] [--request-id id]` | The [project logs](/docs/platform/project-logs/). `--json` gives one JSON event per line. |
| `hola pull [--dir .] [--force] [--skip-routers]` | Exports the project to `hola.yaml`: lambdas (code and entries), databases, collections and indexes, the static website (configuration and files), buckets, containers (`tag:`) and secret names. |
| `hola secrets set NAME [--from-env VAR]`, `list`, `unset NAME` | Stores (from stdin or a variable), lists (present or missing) or deletes the secrets of the project. Never prints values. |
| `hola open` | Prints the project's URL (its first verified host). |
| `hola dev [--port-base 18000] [--platform-bin dir] [--once] [--prune] [--no-watch]` | The [local cloud](/docs/cli/local-cloud/). |
| `hola dev install [--src dir] [--bin dir]` | Builds the platform binaries for `hola dev`. |
| `hola mcp` | MCP server over stdio for AI agents (see [AI agents and MCP](/docs/cli/ai-agents/)). |
| `hola docs` | Prints the guide for AI agents. |
| `hola version` | The version. |

## plan and deploy

Order: databases → collections → indexes → bucket → static files → buckets → lambdas → secrets (orphans) → containers → routers.

Plan actions: `create`, `update`, `delete`, `noop`, `orphan`, `missing` (a secret without value) and `skip` (schedules, `--skip-routers`, containers in `hola dev`).

- **Databases, collections, indexes**: created when missing. An index whose definition changes is deleted and created again.
- **Static files**: only the ones that changed are uploaded.
- **Lambdas**: created or updated by name, patching only the fields that change.
- **Routers**: the `lambda` and `static` routers belong to `hola` and are replaced with a `static` router at `static.path`, `lambda` routers at the literal prefixes of the lambda paths (`/api/patterns/{id}` → `/api/patterns`; without a static website, a single `lambda` router at `/`) and one `container` router per container with `path`. They use **all the verified hosts** of the project, except where a router that is not of `hola` (a `proxy`, for example) already serves the same path. Routers that are not of `hola` are kept as they are. Custom domains are added and verified in the console.
- **Orphans** (`orphan`): resources of the project that are not in the manifest (databases, and the collections and indexes of the managed databases, files of the bucket, lambdas; with the `buckets`/`containers` keys, also buckets and Run services; container secrets). They are only deleted with `--prune` (never buckets with files; containers are stopped). Without a terminal, deleting also needs `--yes`.
- In a terminal and without `--yes`, `deploy` asks for confirmation when there are changes.

If the platform does not accept API keys in the Projects API, `plan` and `deploy` fail with `routers_unavailable`; `--skip-routers` deploys everything else without touching the routers.

## pull

- Replaces ids with placeholders (`${db.main}`, `${bucket.site}`), so the exported code can be deployed to another environment. A local file whose code, with its placeholders filled in, is the code on the platform is left as it is.
- Containers: `tag:` with the deployed tag, `port`, `cpu`, `memory`, `path` (from its router) and `env`. Secrets are exported by name only.
- With an existing `hola.yaml`, it **adds** what is missing (keeping comments and order); what differs is reported as a conflict and only overwritten with `--force`. It never overwrites local files without `--force` (exit code 1 when there are conflicts).

## secrets

```sh
hola secrets set API_TOKEN                 # value from stdin (no echo in a terminal)
printf %s "$TOKEN" | hola secrets set API_TOKEN
hola secrets set API_TOKEN --from-env TOKEN
hola secrets list                          # present or missing
hola secrets unset API_TOKEN
```

`hola secrets set` stores the value as a secret of the environment's project in Glue, encrypted and write-only. `NAME` must be in `secrets:` of `hola.yaml`. Lambdas read the new value with `hola.secret("NAME")` within 30 seconds; containers get it at their next `hola deploy` (the plan redeploys them). Values never appear in the output. Secrets are per project: deploying the same repository to another project needs `hola secrets set` there too.

## Environment variables

| Variable | Use |
|---|---|
| `HOLA_API_KEY`, `HOLA_API_SECRET` | The project API key; they take precedence over `credentials.json` and never touch the disk. |
| `HOLA_ENV` | Default environment. |
| `HOLA_PROJECT_ID` | Project of the environments without `project_id` (it picks the key stored for it; without it, the project of the API key in use). |
| `HOLA_DOMAIN` | Platform domain (overrides the one of the manifest; for local tests). |
| `HOLA_PLATFORM_SCHEME` | `https` (default) or `http`. |
| `HOLA_PLATFORM_PORT` | Port of Glue (default: none). |
| `HOLA_CONFIG_DIR` | Configuration directory (default `$XDG_CONFIG_HOME/hola` or `~/.config/hola`). |
| `HOLA_DOCKER` | Docker binary for `build`/`image` (default `docker`). |
| `HOLA_DEV_BIN` | Directory of the platform binaries of `hola dev` (and destination of `hola dev install`). |
| `HOLA_SRC` | Checkout of the platform repositories for `hola dev install`. |

The CLI calls the services through Glue at `<service>.<domain>` (`projects`, `lambda`, `inceptiondb`, `files`, `instantlogs` and `run`) with the `Api-Key`/`Api-Secret` headers, and the registry `run.<domain>/v2` with the same key as HTTP Basic credentials.

## Exit codes and errors

Errors are `{"code", "message", "hint"}`: on stdout with `--json`, on stderr otherwise, plus `status`, `service` and `request` when they come from the platform. A `deploy --json` that fails halfway returns `{"ok": false, "applied": [...], "error": {...}}`.

| Code | Meaning |
|---|---|
| 0 | OK |
| 1 | Platform or unexpected error (`routers_unavailable`, `pull` conflicts...) |
| 2 | Wrong usage or invalid manifest (`usage`, `invalid_manifest`, `invalid_template`, `unknown_env`, `missing_secrets`, `unknown_secret`, `no_containers`) |
| 3 | Credentials (`missing_credentials`, `unauthenticated`, `forbidden`, `project_mismatch`) |
| 4 | Confirmation needed (`confirmation_required`: add `--yes`; `app_mismatch`: `--replace-app`) |
| 5 | The platform does not answer (`network_error`, `dns_error`) |
| 10 | `plan --exit-code` with pending changes |

## The project has another app

Every deploy records the `project:` of the manifest in the project. When the last app deployed there was a different one, `hola plan` says so first (`app.mismatch` with `--json`) and `hola deploy` stops with `app_mismatch`: it is usually the wrong project or API key. To replace that app, or after renaming `project:`, name it: `hola deploy --replace-app <deployed app>`. `--yes` alone is not enough.
