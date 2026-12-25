# Routing and static sites

Each project has **hosts** (its free subdomain and your own verified domains) and **routers**, which decide what serves each request to those hosts: the project's lambdas, a static website from a bucket, a container, or another HTTP server.

## Routers

A router has a `type`, the `hosts` it serves, optional `paths` and a `config`. Several routers can share a host by serving different paths:

```json
{"routers": [
  {"type": "static",    "hosts": [{"name": "app.example.com"}], "paths": ["/"],
   "config": {"bucket": "bucket-...", "root": "", "index": "index.html", "spa": true}},
  {"type": "lambda",    "hosts": [{"name": "app.example.com"}], "paths": ["/api", "/whoami"], "config": {}},
  {"type": "container", "hosts": [{"name": "app.example.com"}], "paths": ["/svc"], "config": {"service": "api"}},
  {"type": "proxy",     "hosts": [{"name": "other.example.com"}], "config": {"destination": "https://upstream.example"}}
]}
```

| Type | Serves |
|---|---|
| `lambda` | The project's lambdas, by their method and path. It is the default type. |
| `static` | A website from a bucket of the project, see below. |
| `container` | A Run service of the project, see below. |
| `proxy` | Another HTTP server, `config.destination`. |

## Paths

`paths` are path prefixes; no `paths` means `["/"]`.

- On each host, the **longest matching prefix wins**, at segment boundaries: `/api` (or `/api/`) matches `/api`, `/api/` and `/api/x`, never `/apix`.
- The path is **not rewritten**: lambdas and containers see the full path (`/api/x`, not `/x`).
- A request that matches no prefix gets `404 {"error":{"code":"not_found",...}}`.
- When the project login is enabled (`auth.enabled`), `/auth*` is the project's login, before path routing.
- A host with a single router at `/` works exactly as it did before paths existed.

Rules checked when the routers are saved: paths start with `/`, at most 20 per router and 200 characters each, without `..`, spaces, `?`, `#`, `%` or `\`; one (host, path) pair is served by one router only (`400 DuplicatedRoute`; `/api` and `/api/` are the same path); hosts must belong to the project (`400 UnknownHost`).

## Static websites from a bucket

A `static` router publishes the files of a bucket as a website.

| `config` | |
|---|---|
| `bucket` | Required: a bucket id of the project |
| `root` | Optional prefix inside the bucket, such as `dist` |
| `index` | Index document, `index.html` by default |
| `spa` | `true` for single page applications; `false` by default |

- Only `GET` and `HEAD` (other methods get `405`).
- The file is `root` + the request path; paths ending in `/` get the index. Paths with `.` or `..` segments are `404`.
- With `spa: true`, a path that is not found and whose last segment has no `.` serves the root index, so client-side routes work. Otherwise, `404`.
- Responses carry `Content-Type` (by file extension), `ETag` and `Last-Modified`, and answer `If-None-Match`/`If-Modified-Since` with `304` and `Range` requests with `206`. HTML files and the index get `Cache-Control: no-cache`; other files `public, max-age=60`.
- Text files from 1 KiB to 8 MiB (HTML, CSS, JavaScript, JSON, SVG, wasm...) are sent with gzip to the clients that accept it. `Cache-Control: no-transform` in the headers of the router turns it off. The answers of lambdas and containers are not compressed.
- Glue reads the bucket with a read-only identity of the project: the site can never modify files. A bucket of another project answers `404`.

Uploading a file with the same name replaces it, so publishing a new version of the site is uploading its files again. The [hola CLI](/docs/cli/) does this for you and only uploads the files that changed.

Files served directly by the Files service (`files.hola.cloud`) are sandboxed (`Content-Security-Policy: sandbox`): an uploaded HTML page cannot run scripts there. Publish websites with a `static` router on your own host.

### Response headers

`HeadersOut` adds headers to every answer of the router, errors included. In `hola.yaml` it is [`static.headers`](/docs/cli/manifest/).

```json
{"type": "static", "hosts": [{"name": "app.example.com"}], "paths": ["/"], "config": {"bucket": "bucket-123"},
 "HeadersOut": {"Content-Security-Policy": "default-src 'self'; frame-ancestors 'none'", "X-Frame-Options": "DENY"}}
```

Up to 32 headers and 8 KiB per router. The ones that belong to the transport, the cookies or the platform are refused with `400 ReservedHeader`: `Set-Cookie`, `Content-Length`, `Content-Encoding`, `ETag`, `Connection`, `X-Hola-*`...

## Containers

A `container` router sends the requests to a Run service of the project. `config.service` is the service name, such as `api` for the repository `<project-id>/api`.

Glue always tells Run which project the request is for (the router's project, never a value sent by the client), so a router can never reach another project's container. Glue also sets `X-Holacloud-Service: <service>`, replacing any value sent by the client.

| Status | Code | Cause |
|---|---|---|
| 400 | `invalid_service` | The service name is not a valid repository name |
| 502 | `service_not_found` | The project has no such service |
| 503 | `service_unavailable` | The service is suspended or has no running deployment |

Sessions, API keys and workload credentials are resolved for container routers like for any other router, and the container receives the signed identity in `X-Hola-Identity`.

## Managing routers with an API key

The Projects API accepts the project's own API key for two operations, so CI and the [hola CLI](/docs/cli/) can deploy without a browser session:

| Endpoint | |
|---|---|
| `GET /v0/projects/{project_id}` | The project, with its hosts and routers |
| `PATCH /v0/projects/{project_id}/routers` | Replace all the routers: `{"routers": [...]}` |

```bash
curl -X PATCH "https://projects.hola.cloud/v0/projects/project-123/routers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"routers": [{"type": "static", "hosts": [{"name": "app.example.com"}], "paths": ["/"], "config": {"bucket": "bucket-123", "index": "index.html", "spa": true}}]}'
```

- The `PATCH` is a full replacement: send every router, also the ones that do not change.
- With an API key, routers can only use hosts already verified for the project (`400 UnverifiedHost` or `UnknownHost`). Adding a domain still needs a session: add it in the console and verify it with a DNS `TXT` record with the validation token, or a `CNAME` to `hola.cloud`.
- A key of another project gets `403`. Every other endpoint of the Projects API answers `403 ApiKeyNotAllowed` to API keys, and workload credentials are refused (`403`).
