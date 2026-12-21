# Config

Config stores two kinds of JSON documents at `https://config.hola.cloud`:

- **Project configs** (`/v0/configs`): documents of named entries that belong to a project, for the settings of your applications. Use one project per environment, and each environment reads its own configs.
- **User preferences** (`/v1/config`): one free-form JSON object per user, such as the settings of a user interface. Only a user session can read or change it.

## Credentials

| API | Credentials | Permissions |
|---|---|---|
| `/v0/configs` | Project API key, console session with `X-Project`, workload credential | Any identity of the project reads; creating, modifying and deleting needs the owner role (`403 forbidden`). Without a project: `403 project_required`. |
| `/v1/config` | Console session only, with or without `X-Project` | The document of the session's user, the same in every project. API keys and workload credentials get `403 user_required`. |

```bash
curl "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

See [Projects, API keys and identity](/docs/platform/identity/).

## Project configs

A config has a generated `id`, the `project_id` of the credential that created it, and `entries`: a map from a name to `value` (a string), `description` and `isSecret`.

```json
{
  "id": "3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c",
  "project_id": "project-123",
  "entries": {
    "database.host": {"description": "Primary database", "value": "db.example.com", "isSecret": false},
    "feature.newCheckout": {"description": "Enable the new checkout", "value": "true", "isSecret": false}
  }
}
```

- `isSecret` is only stored with the entry: the value is returned as is to every identity of the project.
- The entries of a config cannot be changed: `PATCH` only accepts `name` and `description`, which are not part of the config. To change a value, create a new config and delete the old one.
- Configs of other projects answer `404`.

## User preferences

`GET /v1/config` returns the object of the session's user (`{}` the first time); `PATCH /v1/config` merges a JSON object into it.

```bash
curl "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## API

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

Start with [Getting started](/docs/config/v1/getting-started/) or go to the [API reference](/docs/config/v1/api-reference/).
