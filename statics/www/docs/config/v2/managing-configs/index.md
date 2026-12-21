# Managing configs

## Entries

| Field | Type | Description |
|---|---|---|
| `value` | string | The value. Numbers and booleans are sent as strings (`"true"`); other JSON types are rejected. |
| `description` | string | Free text |
| `isSecret` | boolean | Stored with the entry. It does not hide the value: every identity of the project reads it. |

## List configs

```bash
curl "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
[
  {
    "id": "3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c",
    "project_id": "project-123",
    "entries": {
      "database.host": {"description": "Primary database", "value": "db.example.com", "isSecret": false},
      "feature.newCheckout": {"description": "Enable the new checkout", "value": "true", "isSecret": false}
    }
  }
]
```

## Create a config

```bash
curl -X POST "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"entries": {"database.host": {"value": "db.example.com", "description": "Primary database"}, "feature.newCheckout": {"value": "true", "description": "Enable the new checkout"}}}'
```

`id` and `project_id` are always set by the service: values sent in the body are ignored. The response is `201 Created`.

## Change a config

The entries of a config cannot be modified. `PATCH /v0/configs/{config_id}` only accepts `name` and `description`; they are not part of the config, so the response is the same config. To change a value, create a new config with all its entries and delete the old one.

## Delete a config

```bash
curl -X DELETE "https://config.hola.cloud/v0/configs/3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

The response is the deleted config; a config that does not exist (or belongs to another project) answers `404`.

## User preferences

`/v1/config` keeps one JSON object per user. It needs a console session (with or without `X-Project`): API keys and workload credentials get `403 user_required`.

```bash
curl -X PATCH "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"theme": "dark", "sidebar": {"collapsed": true}}'
```

`PATCH` answers `200` with an empty body and merges the object into the stored one (JSON merge patch): the keys you send replace their values, other keys are kept, and `null` deletes a key.

```bash
curl -X PATCH "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"sidebar": null}'
```

```bash
curl "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

```json
{
  "sidebar": {"collapsed": true},
  "theme": "dark"
}
```
