# hola CLI

`hola` is the command line tool of HolaCloud. It describes a project in a `hola.yaml` file (databases, a static website, lambdas, buckets, configuration, secrets and containers) and deploys it to an environment **deterministically and idempotently**: a second `hola deploy` changes nothing.

It is made for people and for **AI agents** alike: `--json` in every command, JSON errors with `code`, `message` and `hint`, stable exit codes, no interactive questions unless there is a terminal and no `--yes`, and an MCP server (`hola mcp`).

```sh
hola init                 # writes a minimal hola.yaml
hola login                # authorizes this terminal in the browser
hola plan                 # what would change
hola deploy               # applies hola.yaml
hola open                 # the project's URL
hola logs -f              # the project logs, live
hola dev                  # HolaCloud on your machine, redeploys on save
```

## Installation

> **Coming soon.** The `hola` repository is not published yet. It will be `github.com/holacloud/hola`.

With Go 1.26 or later, once the repository is published:

```sh
go install github.com/holacloud/hola/cmd/hola@latest
hola version
```

## First steps

The fastest way to start is [Deploy your first app](/docs/cli/starter/): clone [hola-starter](https://github.com/holacloud/hola-starter), a small app that uses every service, and deploy it to your project step by step. To start from scratch instead:

1. In the directory of your application, authorize the terminal. The command shows a page and a code; in the browser, check that the code is the same, choose a project or create one, and authorize:

   ```sh
   hola login
   ```

2. Write the manifest:

   ```sh
   hola init --project my-site       # uses the project you chose
   ```

3. Edit `hola.yaml`, check it and deploy:

   ```sh
   hola validate
   hola plan
   hola deploy
   hola open
   ```

A small application, a static page with one lambda and a database:

```yaml
project: guestbook

environments:
  prod: { project_id: project-... }

static: { dir: public/, path: /, spa: false, bucket: site }

lambdas:
  - { name: sign, method: POST, path: /api/sign, file: api/sign.js }

databases:
  main:
    collections:
      entries: { indexes: [ { name: by-id, field: id, type: map } ] }
```

`hola deploy` creates the database, the collection and its index, uploads the files of `public/` to the `site` bucket, creates the lambda, and configures the routers of the project's hosts: the website at `/` and the lambda at `/api/sign`. In `api/sign.js`, `${db.main}` is replaced with the id of the database, and the lambda calls InceptionDB with `hola.fetch` (see [Workload identity](/docs/platform/workload-identity/)).

## Learn more

- [Deploy your first app (starter)](/docs/cli/starter/): clone, create a project, log in, plan and deploy; then the same repository to a second project.
- [The hola.yaml manifest](/docs/cli/manifest/): every section of the file.
- [Commands](/docs/cli/commands/): what each command does, environment variables and exit codes.
- [Local cloud: hola dev](/docs/cli/local-cloud/): run HolaCloud on your machine.
- [AI agents and MCP](/docs/cli/ai-agents/): the MCP server and the workflow for agents.
