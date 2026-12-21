# Workload identity

Code that runs on HolaCloud calls the platform services (InceptionDB, Files, InstantLogs...) without API keys. The platform gives each lambda and each container a short-lived **workload credential** of its own project, the same way a cloud instance gets credentials from its metadata service.

## Workload credentials

A workload credential is a token `holawl1.<payload>.<signature>`, signed by Glue, sent in the `Authorization` header:

```http
Authorization: Bearer holawl1....
```

- It belongs to one project and one workload: `lambda:<lambda id>` or `run:<deployment id>`. Glue turns it into an identity of kind `workload` of that project.
- It lives 15 minutes by default (between 1 and 60 minutes).
- It only acts on its own project: on platform services, an `X-Project` naming another project gets `403`; on the hosts of another project, `403`.
- An invalid or expired credential always gets `401`. A credential sent any other way (without the `Bearer` scheme, as a password, in `Api-Key`/`Api-Secret`) is refused with `401` instead of being forwarded.
- Glue never forwards the `Authorization` header to the service.
- On your project's own hosts it is only taken when API keys are enabled in the project; otherwise it is removed and the request continues anonymously.
- It cannot manage projects: the Projects API refuses it with `403`.

You never create workload credentials yourself: the platform service that runs your code asks Glue for them (`POST https://glue2.hola.cloud/v1/workload-credentials`, reserved to platform services) and hands them over.

## In lambdas: `hola`

The lambda runtime has a `hola` object:

| Function | Returns |
|---|---|
| `hola.url(service)` | The URL of a platform service, such as `https://inceptiondb.hola.cloud` for `"inceptiondb"`. `service` must be a lowercase DNS label. |
| `hola.token()` | A workload credential `holawl1...` for this lambda's project. |
| `hola.fetch(service, path, options)` | `fetch(hola.url(service) + path, options)` with `Authorization: Bearer <hola.token()>` added. |

```javascript
// list the databases of the lambda's project
var r = hola.fetch("inceptiondb", "/v1/databases", { method: "GET" });
if (r.error || r.statusCode >= 300) {
  console.error("list failed: " + (r.error || r.body));
}
write(r.body);

// the same, by hand
var r2 = fetch(hola.url("inceptiondb") + "/v1/databases", {
  headers: { Authorization: "Bearer " + hola.token() },
});
```

- The project is always the lambda's project, never something taken from the caller (headers, identity or domain).
- `hola.token()` caches the credential and renews it before it expires, so calling it on every request is cheap.
- `hola.fetch` replaces any `Authorization` of `options.headers`, `path` must start with `/`, and the credential is only sent to that platform host: redirects to other domains do not carry it. It returns the same as `fetch` (`status`, `statusCode`, `body`, `error`) and has the same limits.
- They throw a JavaScript error when there is no credential: for example `hola.token: workload credentials not configured`, or for a lambda created before projects (it has no project).
- The credential is a secret of the project: do not write it in a response or in the logs.
- In the local runners (`lc run`, `lc start`), `hola.url` works and `hola.token` and `hola.fetch` throw (there is no project).

With the [hola CLI](/docs/cli/manifest/), lambda code also receives the ids of the project's resources at deploy time (`${db.main}`, `${bucket.uploads}`), so a lambda needs no configuration at all:

```javascript
var DB = "${db.main}";
var r = hola.fetch("inceptiondb", "/v1/databases/" + DB + "/collections/items:insert", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ id: uuid(), name: "first" }),
});
```

## In containers: `HOLA_TOKEN_URL`

Every Run container receives, besides its own environment and secrets, these variables:

| Variable | Value |
|---|---|
| `HOLA_PROJECT_ID` | The project that owns the service |
| `HOLA_DEPLOYMENT_ID` | The deployment id (the `resource_id` of its logs) |
| `HOLA_SERVICE` | The service repository, `<project-id>/<app>` |
| `HOLA_DOMAIN` | The platform domain, `hola.cloud` |
| `HOLA_API_URL` | The platform base URL, `https://hola.cloud` |
| `PORT` | The internal port, unless you define `PORT` yourself |
| `HOLA_TOKEN_URL` | The metadata endpoint that gives workload credentials |
| `HOLA_METADATA_SECRET` | The container's secret for `HOLA_TOKEN_URL` |

These variables always win over a variable or secret of yours with the same name, so the container can trust them. `HOLA_TOKEN` is reserved and never set: a token in a variable would expire while the container runs.

Ask `HOLA_TOKEN_URL` for a credential, sending the secret in the `X-Hola-Metadata-Secret` header (never in the query string), and use it as a bearer token:

```sh
TOKEN=$(curl -s -H "X-Hola-Metadata-Secret: $HOLA_METADATA_SECRET" "$HOLA_TOKEN_URL" | jq -r .token)
curl -H "Authorization: Bearer $TOKEN" https://inceptiondb.hola.cloud/v1/databases
```

The response is:

```json
{"token": "holawl1...", "expires_at": 1766224800, "project_id": "project-123", "workload": "run:<deployment id>"}
```

The returned token is always valid for at least two minutes. Ask again when it has less than a minute left or when a call gets `401`: it is cheap, Run caches it.

The endpoint only answers the container it was given to, while its deployment is alive:

| Status | Code | Cause |
|---|---|---|
| 401 | `missing_secret` | No `X-Hola-Metadata-Secret` header |
| 401 | `invalid_secret` | A wrong secret, or the deployment is no longer running |
| 403 | `forbidden_source` | The request does not come from the container's own address |
| 502 | `mint_failed` | Glue did not issue the credential |

`HOLA_TOKEN_URL` and `HOLA_METADATA_SECRET` are only set when the Run installation has the metadata endpoint enabled and the service belongs to a project.
