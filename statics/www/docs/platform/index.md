# Platform overview

HolaCloud is a set of services (databases, functions, files, logs, containers...) behind a single gateway, Glue. This section explains what they have in common: projects, credentials, identity, logs and routing. Read it before the documentation of each service.

## Everything belongs to a project

A **project** is the unit of ownership. Every resource you create (a database, a lambda, a bucket, a logger, a container service...) belongs to the project of the credential that created it, and every API key belongs to exactly one project. A project also has its own logs and its own hosts.

Use one project per environment: staging and production are two separate projects, each with its own API keys.

## Deleting and restoring a project

When you delete a project, its hosts and API keys stop working and its containers are stopped. Its data is kept for **30 days**. During that time any owner can restore it in the console, in **Proyectos**, under "Proyectos eliminados", and it comes back as it was: data, configuration, API keys, hosts and the containers that were running.

- After 30 days all its data is deleted **for good** and it can no longer be restored. The backups of the platform may keep it until they expire, and the platform's internal files may still hold traces, out of reach of any API, of your lambdas' code, your configuration, your secrets (encrypted) and the names of your files.
- While deleted, it does not count towards the project limit of your plan. To restore it you need room for one more.
- Another project can use its domains meanwhile. If so, it is restored without them.
- What lives only in memory is not kept if the service restarts: Queues messages and Scheduler tasks.
- If the platform administrators deleted it, only they can restore it.

## One gateway, one credential

All the traffic to the platform passes through Glue: the service hosts (`<service>.hola.cloud`) and the hosts of your projects. Glue authenticates the request once, resolves its project and forwards it to the service with a signed identity. The services do not have credentials of their own: the same project API key works with all of them.

| Host | Service |
|---|---|
| `console.hola.cloud` | Web console |
| `projects.hola.cloud` | Projects API: projects, API keys, hosts and routers |
| `inceptiondb.hola.cloud` | InceptionDB |
| `lambda.hola.cloud` | Lambda management API |
| `files.hola.cloud` | Files |
| `instantlogs.hola.cloud` | InstantLogs |
| `run.hola.cloud` | Run: API and Docker registry |
| `config.hola.cloud` | Config |
| `scheduler.hola.cloud` | Scheduler |
| `queues.hola.cloud` | Queues |
| `kvnode.hola.cloud` | KVNode |
| `glue2.hola.cloud` | Glue2 API: identity keys, usage |

There are three kinds of credentials:

| Credential | Sent as | Used by |
|---|---|---|
| Browser session | Cookie, plus `X-Project: <project-id>` to choose the project | People in the console |
| Project API key | `Api-Key` and `Api-Secret` headers | Scripts, CI, the `hola` CLI, your servers |
| Workload credential | `Authorization: Bearer holawl1...` | Code running on HolaCloud (lambdas, containers) |

```bash
curl "https://instantlogs.hola.cloud/v1/project/logger" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Errors

Authentication and project errors have the same JSON shape in every service:

```json
{"error": {"code": "project_required", "message": "...", "hint": "...", "docs_url": "...", "request_id": "..."}}
```

| Status | Code | Meaning |
|---|---|---|
| 401 | `unauthenticated` | No credential, or an invalid or expired one |
| 403 | `project_required` | The credential has no project (a session without `X-Project`) |
| 403 | `forbidden` | The credential belongs to the project but cannot do this |

`code` is stable, so programs (and AI agents) can branch on it; `hint` says how to fix the error.

## In this section

- [Projects, API keys and identity](/docs/platform/identity/): project API keys, sessions, the identity that Glue signs and who owns what.
- [Project logs](/docs/platform/project-logs/): the logger of every project, with the logs of lambdas, containers and Glue.
- [Workload identity](/docs/platform/workload-identity/): how lambdas and containers call the platform without API keys.
- [Verify who calls your container](/docs/platform/verify-identity/): the signed identity, with code for Go.
- [Routing and static sites](/docs/platform/routing/): routers, path prefixes, static websites from a bucket and containers.

To describe a whole project as code and deploy it with one command, see the [hola CLI](/docs/cli/).

## Other installations

`hola.cloud` is the default domain of the platform. Other installations (for example a staging platform) use their own domain, and all the hosts of these pages change with it: `console.<domain>`, `inceptiondb.<domain>` and so on.
