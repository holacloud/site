# Projects, API keys and identity

Glue authenticates every request once, with a session, a project API key or a workload credential, and resolves the **project** the request acts on. Services receive that result as a signed identity and never see your credentials.

```
client ──(cookie | Api-Key/Api-Secret | Bearer holawl1...)──▶ Glue ──(X-Hola-Identity)──▶ service
```

## Project API keys

A project API key is a pair: a public `Api-Key` and a private `Api-Secret`. It belongs to exactly one project and acts only on it.

Create one in the console (**project > API keys**). The secret is shown only once: store it in a secret manager or in environment variables, never in your code.

Send both headers to any platform host. The same key works with every service:

```bash
curl "https://inceptiondb.hola.cloud/v1/databases" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

The Docker registry of Run takes the same key as a user name and password:

```bash
docker login run.hola.cloud -u "$HOLA_API_KEY" -p "$HOLA_API_SECRET"
```

API keys can also be managed with the Projects API, with a console session. A key must name exactly one project in its scopes (otherwise `400 ProjectRequired`):

```bash
curl -X POST "https://projects.hola.cloud/v0/apikeys" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"name": "ci", "scopes": [{"projects": ["project-123"], "host_rules": {"*": "{}"}}]}'
```

The response contains the `key` and the `secret`. See [Managing API Keys](/docs/glue2/v1/api-keys/) for listing, rotating and deleting keys.

An API key can read the project and replace its routers in the Projects API (see [Routing](/docs/platform/routing/)). Everything else there (creating or deleting projects, owners, API keys, host validations) needs a session: API keys get `403 ApiKeyNotAllowed`.

## Sessions

People use the console with a browser session (login with Google or GitHub). A session belongs to a user, who can be an owner of several projects, so requests made with a session choose the project with the `X-Project: <project-id>` header. Glue checks that the user is a member of that project before using it; a request with several `X-Project` headers is refused with `400`.

## Workload credentials

Code that runs on HolaCloud (lambdas and containers) does not need API keys: the platform gives it a short-lived credential of its own project. See [Workload identity](/docs/platform/workload-identity/).

## The signed identity

Glue forwards every authenticated request with an `X-Hola-Identity` header: a token signed by Glue with Ed25519 (`hola1.<payload>.<signature>`). It says:

- the **project** the request acts on (the owner of every resource it creates or reads);
- the **kind** of caller: `user`, `apikey`, `workload` or `service`;
- the user behind the call (the session's user, or the creator of the API key) and its roles;
- a **request id**, also in the `X-Request-Id` header, to correlate logs.

Tokens live for 60 seconds and are signed for the host the request was addressed to, so a token received by one service cannot be replayed against another one. Glue's public keys are published at `https://glue2.hola.cloud/.well-known/hola-identity-keys`.

Services trust only this header. Identity headers sent by clients, such as `X-Glue-Authentication`, `X-Holacloud-Project-Id` or `X-Holacloud-Tenant-Project-Id`, are not trusted, and `X-Project` is only read by Glue.

Your own code receives the verified identity too:

- In a lambda, `auth()` returns the caller (`user.{id,nick,email,picture}`, `kind`, `subject`, `project`, `route_project`, `roles`, `request_id`, `api_key`) or `null` for anonymous requests. The signed token itself is not visible to the lambda.
- A container receives the `X-Hola-Identity` header as Glue sent it. See [how to verify it](/docs/platform/verify-identity/).

## Who owns what

| Service | What belongs to the project |
|---|---|
| InceptionDB | Databases |
| Lambda | Lambdas |
| Files | Buckets (files belong to the project of their bucket) |
| InstantLogs | Loggers, including the [project logger](/docs/platform/project-logs/) |
| Run | Container services: the repository `<project-id>/<app>` of the registry |
| Config | `v0` configs (`v1` holds per-user preferences) |
| Scheduler | Schedulers: each project has its own namespace |
| Queues | Queues: each project has its own namespace, so two projects can both have a `jobs` queue |
| KVNode | Collections: each project has its own namespace |

The rules are the same everywhere:

- Any identity of the project (a member's session or a project API key) can read the project's resources. Creating, modifying and deleting them needs the **owner** role; today every member and every project API key is an owner.
- Resources of other projects answer `404` (or `403`), never their contents.
- Calls without a project get `403 project_required`.

### Resources created before projects

Resources created before projects existed have no project. They stay available to the users that own them, with a session and without `X-Project`, but never to API keys. Creating resources without a project is deprecated and only allowed to user sessions.
