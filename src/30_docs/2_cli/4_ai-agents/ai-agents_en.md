# AI agents and MCP

HolaCloud is designed to be operated by AI agents as well as by people: one credential, one manifest, one CLI, JSON everywhere and errors that say how to fix them.

## Documentation for agents

- [`/llms.txt`](/llms.txt) is an index of the most useful pages of this site, with one line about each.
- Every page of the documentation is also available as plain markdown: add `index.md` to its URL, for example [`/docs/cli/index.md`](/docs/cli/index.md).
- `hola docs` prints a concise guide for agents (the same text as the MCP resource `hola://docs`).

## The CLI with --json

- Use `--json` always: one JSON document on stdout per command (`hola logs`: one JSON event per line).
- Errors are `{"code", "message", "hint"}`; follow the `hint`. Exit codes are stable (see [Commands](/docs/cli/commands/)).
- Without a terminal there are no questions: `deploy` applies directly and only requires `--yes` when the plan deletes something.
- Credentials from `HOLA_API_KEY`/`HOLA_API_SECRET` never touch the disk.
- There is no tool to log in or to create projects: a person decides which project the server works on. An agent that can run commands can run `hola login --json` in the background and give you the URL and the code. The server uses the new key without a restart.

Recommended workflow:

1. Edit `hola.yaml` and the files it points to.
2. `hola validate --json`: fix every error.
3. `hola plan --json`: review `changes[].action`, `summary` and `warnings`, and tell the user what will change.
4. `hola deploy --json`.
5. `hola plan --exit-code` must exit with 0 (nothing left to change).
6. `hola logs --json --tail 50` to check the lambdas and containers, and `hola open` for the URL.

To try changes first, run [`hola dev --json`](/docs/cli/local-cloud/) in the background and work against the `dev` environment.

## The MCP server

`hola mcp` is an [MCP](https://modelcontextprotocol.io) server (JSON-RPC 2.0 over stdin/stdout) that lets an agent operate the project of its working directory, the one with `hola.yaml`. It never asks questions and only writes the protocol to stdout.

Register it from the project directory:

```sh
claude mcp add hola -- hola mcp
```

In any other client:

```json
{
  "mcpServers": {
    "hola": { "command": "hola", "args": ["mcp"], "env": { "HOLA_ENV": "staging" } }
  }
}
```

Tools (the result is the same JSON as `--json`; errors carry `isError` and `{code, message, hint}`):

| Tool | What it does |
|---|---|
| `hola_validate {dir?}` | `hola validate`, without calling the platform. |
| `hola_plan {dir?, env?, prune?, skip_routers?}` | The plan, as `hola plan --json`. |
| `hola_deploy {dir?, env?, prune?, skip_routers?, confirm}` | Applies the plan. Requires `confirm: true` (also to delete with `prune`). |
| `hola_logs {env?, source?, grep?, request_id?, limit?, since?}` | The last events (100 by default, at most 1000, long messages trimmed, 256 KiB in total). No `follow`. |
| `hola_whoami {env?}` | The project of the API key and whether it matches the environment (without the key). |
| `hola_open {env?}` | The project's URL (does not open a browser). |
| `hola_resources {env?}` | Lambdas, databases with collections and indexes, buckets, containers (state, tag, `env` keys and secret names, never values), routers and hosts. |
| `hola_db_find {env?, database, collection, filter?, limit?}` | Read-only query of a collection (1 document by default, at most 200). `filter` is a filter (`{"name": "Ana"}`) or an InceptionDB `find` body (`{"index": "by-id", "value": "x"}`). |
| `hola_pull {dir, env?, force?, skip_routers?}` | `hola pull --dir`. |

Resources: `hola://manifest` (the `hola.yaml`) and `hola://docs` (the guide for agents).

## Safety rules

- `dir` is relative to the server's working directory and must stay inside it, and so must the paths of the manifest (`path_outside_root` otherwise). Only `hola_pull` writes files, and only in `dir`.
- Credentials come from `HOLA_API_KEY`/`HOLA_API_SECRET` or `hola login`, as in the CLI, and never appear in the responses.
- `hola_deploy` without `confirm: true` does nothing (`confirmation_required`). Use `prune` only when the user asked to delete resources: it deletes every `orphan` of the plan, and data in a deleted database or collection is lost.
- There is no tool to store secrets: values never pass through the agent. When the plan shows `missing`, the user runs `hola secrets set NAME` in their terminal.
- Routers that are not of `hola` (`proxy`...) are listed without their `config` or headers.

## Common errors

| Code | Fix |
|---|---|
| `invalid_manifest` | Run `hola_validate` and fix every error (with line numbers for typos) |
| `invalid_template` | `${db.x}` names a database that is not in `databases:` |
| `missing_credentials` | `hola login` (a person approves it in the browser) or `HOLA_API_KEY`/`HOLA_API_SECRET` |
| `unauthenticated`, `forbidden` | Wrong or revoked key: create a new one in console > project > API keys |
| `project_mismatch` | The key is of another project: fix `project_id` or the key (`hola_whoami`) |
| `confirmation_required` | Deploy needs `confirm: true` (CLI: `--yes` to delete without a terminal) |
| `missing_secrets` | The user runs `hola secrets set NAME` (never pass the value yourself) |
| `deploy_failed` | The container exited or failed its probe: `hola_logs` with `source: run`, fix, deploy again |
| `dev_not_running` | Start `hola dev` in the project directory |
| `network_error`, `dns_error` | The platform is unreachable: check `HOLA_DOMAIN`, `HOLA_PLATFORM_SCHEME`, `HOLA_PLATFORM_PORT` |
