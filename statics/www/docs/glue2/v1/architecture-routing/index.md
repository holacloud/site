<h1>Architecture & Routing</h1>

Glue2 is the central reverse proxy that sits in front of every HolaCloud service. All incoming traffic — whether from browser users, API clients, or internal services — passes through Glue2 before reaching its destination.

## Reverse Proxy

Glue2 operates as a Layer-7 reverse proxy. It terminates TLS, inspects each request, authenticates the caller, and then forwards the request to the appropriate backend service. No external traffic reaches HolaCloud services directly; Glue2 is the single entry point.

```
Client ──▶ Glue2 (auth check) ──▶ Backend Service
              │
              ├──▶ InceptionDB
              ├──▶ Lambda
              ├──▶ Files
              ├──▶ Config
              ├──▶ KVNode
              ├──▶ Scheduler
              └──▶ Logs
```

## Virtual Host Routing

Glue2 routes requests based on the `Host` header. The platform services have reserved hosts:

| Host | Service |
|------|---------|
| `console.hola.cloud` | HolaCloud Console |
| `projects.hola.cloud` | Projects API (projects, API keys, hosts, routers) |
| `inceptiondb.hola.cloud` | InceptionDB |
| `lambda.hola.cloud` | Lambda management API |
| `files.hola.cloud` | Files |
| `instantlogs.hola.cloud` | InstantLogs |
| `run.hola.cloud` | Run API and Docker registry |
| `config.hola.cloud` | Config |
| `scheduler.hola.cloud` | Scheduler |
| `queues.hola.cloud` | Queues |
| `kvnode.hola.cloud` | KVNode |
| `glue2.hola.cloud` | The API of Glue2 itself (version, identity keys, usage) |

Every other host belongs to a project: the subdomain the project receives when it is created, or a custom domain verified for it. Each project host is served by the project's routers (`lambda`, `static`, `container` or `proxy`), which can split a host by path prefix. See [Routing and static sites](/docs/platform/routing/).

## The Proxy Flow

1. Client sends an HTTP request to a platform host or to a host of a project.
2. Glue2 terminates the TLS connection and reads the `Host` header.
3. Glue2 authenticates the caller (session cookie, project API key or workload credential) and resolves the project the request acts on. An invalid credential is rejected with `401`.
4. For a project host, Glue2 picks the router by the longest matching path prefix.
5. Glue2 removes the identity headers sent by the client and adds its signed identity.
6. The request is forwarded to the backend service.
7. The backend response is streamed back to the client, and Glue2 writes the access log of the project.

## Forwarded Headers

When forwarding to a backend, Glue2 sets:

| Header | Description |
|--------|-------------|
| `X-Hola-Identity` | Ed25519-signed identity of the caller: project, kind (`user`, `apikey`, `workload`, `service`), user, roles and request id. Valid for 60 seconds, for the addressed host only |
| `X-Request-Id` | Request id, also in the identity and in the access log |
| `X-Holacloud-Project-Id` | The project that owns the route (Glue2 always sets it; client values are removed) |
| `X-Holacloud-Service` | For `container` routers, the Run service to serve the request |
| `X-Forwarded-For` | Original client IP address |
| `X-Forwarded-Proto` | Original protocol (`http` or `https`) |

Services verify `X-Hola-Identity` with Glue2's public keys (`https://glue2.hola.cloud/.well-known/hola-identity-keys`) and trust no other identity header. The `Authorization` header of workload credentials is never forwarded. See [Projects, API keys and identity](/docs/platform/identity/).

## The Glue2 API

Glue2 serves a small API of its own at `https://glue2.hola.cloud`: its version, the public keys of the signed identity and the usage of your project. The `/v0/*` endpoints (hosts, traffic stats, status of the projects) are reserved to platform admins. See the [API reference](/docs/glue2/v1/api-reference/).

```bash
curl "https://glue2.hola.cloud/.well-known/hola-identity-keys"
```

## Next Steps

- Learn about authentication mechanisms in [Authentication](/docs/glue2/v1/authentication/).
- Learn how to manage API keys in [Managing API Keys](/docs/glue2/v1/api-keys/).
