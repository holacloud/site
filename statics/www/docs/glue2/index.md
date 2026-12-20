# Glue2

Glue2 is the central API gateway for HolaCloud. It authenticates every incoming request once, resolves the project it acts on, routes it to the right backend, and writes the access log of the project. All traffic to HolaCloud services and to the hosts of your projects passes through Glue2.

## Authentication

Glue2 accepts three kinds of credentials:

### Sessions
Browser sessions of the console users (login with Google or GitHub). Requests choose their project with the `X-Project: <project-id>` header; Glue2 checks that the user is a member of it.

### Project API keys
Machine-to-machine access with a key and secret pair, sent in the `Api-Key` and `Api-Secret` headers. Each key belongs to one project and works with every service.

### Workload credentials
Short-lived `holawl1...` tokens, sent as `Authorization: Bearer`, that lambdas and containers use to call the platform as their own project. See [Workload identity](/docs/platform/workload-identity/).

## Signed identity

Services never see your credentials. Glue2 forwards each authenticated request with `X-Hola-Identity`, a short-lived Ed25519-signed token with the project, the kind of caller (`user`, `apikey`, `workload`, `service`) and a request id. Services trust only that header: identity headers sent by clients (`X-Glue-Authentication`, `X-Holacloud-*`) are not trusted. See [Projects, API keys and identity](/docs/platform/identity/).

## Routing

Glue2 routes requests by the `Host` header and then by path. The platform services have their own hosts (`inceptiondb.hola.cloud`, `files.hola.cloud`...). The hosts of each project are served by the project's **routers**:

| Router | Serves |
|---|---|
| `lambda` | The project's lambdas |
| `static` | A static website from a bucket of the project |
| `container` | A Run service of the project |
| `proxy` | Another HTTP server |

Routers can share a host by serving different path prefixes (`/`, `/api`, `/svc`); the longest matching prefix wins. See [Routing and static sites](/docs/platform/routing/).

```
┌─────────────┐     ┌──────────┐     ┌──────────────────────────┐
│   Client    │────▶│  Glue2   │────▶│ lambda / static /        │
└─────────────┘     └──────────┘     │ container / proxy router │
                           │         └──────────────────────────┘
                           ├────▶ InceptionDB
                           ├────▶ Lambda
                           ├────▶ Files
                           └────▶ InstantLogs / Run / etc.
```

## Access Logs

Every request to a project's hosts, and every call a project makes to the platform services with its credentials, is logged with its host, method, path, status, size, duration, client address, user agent and request id. The log goes to the [project logger](/docs/platform/project-logs/) with `source: glue`, next to the logs of the lambdas and containers that served the request.
