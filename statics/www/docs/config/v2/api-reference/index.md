# Config API reference

Base URL: `https://config.hola.cloud`

## Authentication

Credentials go to Glue, which forwards a signed identity to Config. See [Projects, API keys and identity](/docs/platform/identity/).

| API | Credentials | Permissions |
|---|---|---|
| `/v0/configs` | Project API key, console session with `X-Project`, workload credential | Any identity of the project reads; creating, modifying and deleting needs the owner role (`403 forbidden`). Without a project: `403 project_required`. |
| `/v1/config` | Console session only, with or without `X-Project` | The document of the session's user, the same in every project. API keys and workload credentials get `403 user_required`. |

```bash
curl "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/v0/configs` | [List the configs of the project](/docs/config/v1/api-reference/list-configs/) |
| POST | `/v0/configs` | [Create a config](/docs/config/v1/api-reference/create-config/) |
| GET | `/v0/configs/{config_id}` | [Get a config](/docs/config/v1/api-reference/get-config/) |
| PATCH | `/v0/configs/{config_id}` | [Patch a config](/docs/config/v1/api-reference/patch-config/): does not change `entries` |
| DELETE | `/v0/configs/{config_id}` | [Delete a config](/docs/config/v1/api-reference/delete-config/) |
| GET | `/v1/config` | [Get the user's preferences](/docs/config/v1/api-reference/get-user-config/) |
| PATCH | `/v1/config` | [Merge into the user's preferences](/docs/config/v1/api-reference/update-user-config/) |
| GET | `/openapi.json` | [OpenAPI spec](/docs/config/v1/api-reference/openapi/), without credentials |
| GET | `/version` | [Service version](/docs/config/v1/api-reference/version/), without credentials |

## Errors

Authentication and permission errors use the platform format:

```json
{"error": {"code": "user_required", "message": "this endpoint stores the preferences of a user", "hint": "call it with a user session; project configs are under /v0/configs"}}
```

A missing config is `404` with `{"error": {"name": "NotFound", "message": "Config not found"}}`.

| Status | Error | Cause |
|---|---|---|
| 400 | | Malformed JSON body |
| 401 | `unauthenticated` | No credential, or an invalid one |
| 403 | `project_required` | `/v0`: the credential has no project |
| 403 | `forbidden` | `/v0`: not an owner of the project (writes) |
| 403 | `user_required` | `/v1`: the credential is not a user session |
| 404 | `NotFound` | The config does not exist or belongs to another project |
| 500 | | A body that does not match the types, such as a non-string `value` or an empty body |
