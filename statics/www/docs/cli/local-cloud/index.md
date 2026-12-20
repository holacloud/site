# Local cloud: hola dev

`hola dev` runs HolaCloud on your machine for the project of the current directory, with a single command:

```sh
cd my-app
hola dev
#   App:  http://my-app.localhost:18000/
#   Logs: hola logs --env dev -f
```

1. It starts the platform on `127.0.0.1`: Glue, InceptionDB, InstantLogs, Lambda and Files. Run containers are not supported yet: the plan lists the `containers` of the manifest as `skip` (with a warning) and deploys everything else, without their routers.
2. The first time, it seeds a development user, the project, a project API key and the verified host `<project>.localhost`.
3. It deploys `hola.yaml` to the **`dev`** environment with the same code as `hola deploy`. There is no need to declare `dev` in the manifest, nor a `project_id`: the `hola.yaml` written by `hola init` is enough.
4. It watches the manifest, the static directory and the lambda files, and redeploys as soon as they stop changing (300 ms), printing what changed and what was applied. A broken manifest is reported, but `hola dev` keeps running: fix it and save.
5. Ctrl+C stops every service. If a service crashes, `hola dev` shows the last lines of its log and stops everything (exit code 1).

`*.localhost` resolves to `127.0.0.1` in browsers and on Linux.

## The dev environment in other commands

While `hola dev` runs, `--env dev` (or `HOLA_ENV=dev`) targets that local cloud from `plan`, `deploy`, `logs`, `open` and the MCP tools (`env: "dev"`):

```sh
hola logs --env dev -f
hola plan --env dev
hola open --env dev        # http://<project>.localhost:18000/
hola dev --once            # deploys to the running local cloud and exits
```

Without `hola dev` running, `--env dev` fails with `dev_not_running` (exit code 5). If the manifest declares a `dev` environment, that one wins and the local cloud is not used.

## Data

Everything lives in `.hola/dev/` inside the project, which has its own `.gitignore`:

| File | What it is |
|---|---|
| `state.json` | Where the running cloud is (pid, ports, project, URL); deleted on stop |
| `secrets.json` (0600) | Glue's identity key, the services' database credentials, the API key of the `dev` project |
| `data/` | Data of InceptionDB, Files and InstantLogs: kept between runs |
| `logs/<service>.log` | Output of each service |

`rm -rf .hola/dev` starts from scratch.

## Ports

From `--port-base` (18000 by default) it uses 10 ports: Glue on the base, InceptionDB +1, Files +2, Lambda +3/+4, InstantLogs +5. If a port is in use it fails with `port_in_use`: stop the other cloud or use another base (`--port-base 18100`). Two projects at the same time need different bases.

## Security

Glue listens only on `127.0.0.1` in development mode: the development login only exists on that machine and on `*.localhost` hosts. The services get a minimal environment (without your `HOLA_*` variables). Lambdas can call `*.localhost`, only locally.

## Platform binaries

`hola dev` looks for the `glue2`, `inceptiondb-saas`, `instantlogs-saas`, `lambdas` and `files` binaries in `--platform-bin`, else in `$HOLA_DEV_BIN`, else in `~/.local/share/hola/bin` (`$XDG_DATA_HOME/hola/bin`) and finally in the `PATH`. `hola dev install` builds them from a checkout of the platform repositories:

```sh
HOLA_SRC=~/src/holacloud hola dev install     # -> ~/.local/share/hola/bin
hola dev install --src <dir> --bin <dir>      # another destination
```

## hola dev --json

For AI agents: one JSON object per line, with `event` and `ts`.

| `event` | Fields |
|---|---|
| `starting`, `progress` | `project`, `dir`, `ports` / `step` |
| `started` | `env`, `project_id`, `endpoint`, `ports`, `pid`, `logs_dir` |
| `deployed` | `applied` (changes applied), `summary`, `warnings`, `trigger` (the files that triggered it; `null` the first time), `duration_ms`, `url` |
| `url` | `url`, `host`, `project_id`, `env`, `logs` |
| `watching`, `changed` | `paths` |
| `error` | `phase` (`manifest`, `start`, `deploy`, `service`) and `error` (`{code, message, hint}`) |
| `stopping`, `stopped` | |

An agent can run `hola dev --json` in the background, wait for the `url` event, test the app at that URL, edit files, wait for the next `deployed` (or `error`) and read the logs with `hola logs --env dev --json`.
