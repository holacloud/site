# Glue2 API Reference

Glue2 is the gateway in front of every HolaCloud host. Besides routing, it serves a small API of its own at `https://glue2.hola.cloud`. The Projects API (projects, hosts, routers, API keys) is served at `https://projects.hola.cloud`: see [Managing API Keys](/docs/glue2/v1/api-keys/) and [Routing and static sites](/docs/platform/routing/).

## Authentication

The public endpoints need no credentials. The usage of a project is read with a project API key (`Api-Key` and `Api-Secret` headers) or a console session with `X-Project: <project-id>`. See [Projects, API keys and identity](/docs/platform/identity/).

The `/v0/*` endpoints are reserved to **platform admins**: the console session of a user listed in Glue2's admin configuration. API keys are never admins. Requests without credentials get `401`; API keys and users who are not admins get `403`.

## Public endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/version` | [Version of Glue2](/docs/glue2/v1/api-reference/get-version/) |
| `GET` | `/.well-known/hola-identity-keys` | [Public keys that verify `X-Hola-Identity`](/docs/glue2/v1/api-reference/identity-keys/) |
| `GET` | `/openapi.json` | [OpenAPI specification](/docs/glue2/v1/api-reference/openapi-spec/) |

## Project endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/v1/usage` | Usage of the caller's project |

```bash
curl "https://glue2.hola.cloud/v1/usage?from=2026-12-01T00:00:00Z&to=2027-01-01T00:00:00Z&granularity=day" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{
  "project_id": "project-123",
  "from": "2026-12-01T00:00:00Z",
  "to": "2027-01-01T00:00:00Z",
  "granularity": "day",
  "lines": [
    {"project_id": "project-123", "service": "glue", "meter": "requests", "unit": "count", "bucket": "2026-12-01T00:00:00Z", "quantity": 1520}
  ]
}
```

`from` and `to` are RFC 3339 times (`from` defaults to the start of the current month); `granularity` is `hour`, `day` or empty for the whole range.

## Platform services

Used by the platform services themselves, with their service API keys:

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/v1/usage` | Report usage records |
| `POST` | `/v1/workload-credentials` | Issue a workload credential for a lambda or a container, see [Workload identity](/docs/platform/workload-identity/) |

## Platform admins

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/v0/virtualhosts` | [List the hosts known by the gateway](/docs/glue2/v1/api-reference/list-virtualhosts/) |
| `GET` | `/v0/stats` | [Traffic statistics per host](/docs/glue2/v1/api-reference/traffic-stats/) |
| `GET` | `/v0/status` | [Status of the first host of every project](/docs/glue2/v1/api-reference/backend-status/) |
| `GET` | `/v0/usage` | Usage of every project, or of one with `?project=<project-id>` |
