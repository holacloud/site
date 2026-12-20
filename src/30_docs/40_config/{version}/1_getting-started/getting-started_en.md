# Getting started

This guide creates a project config, reads it from the API and from a lambda, and deletes it. You need a project API key: create one in the console (**project > API keys**) and keep it in two environment variables.

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

## 1. Create a config

```bash
curl -X POST "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"entries": {"database.host": {"value": "db.example.com", "description": "Primary database"}, "feature.newCheckout": {"value": "true", "description": "Enable the new checkout"}}}'
```

The response is `201 Created` with the new config:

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

The config belongs to the project of the API key. Every `value` is a string.

## 2. Read it

```bash
curl "https://config.hola.cloud/v0/configs/3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

`GET /v0/configs` lists all the configs of the project.

## 3. Read it from a lambda

Code running on HolaCloud reads the configs of its project with its workload credential, without API keys (see [Workload identity](/docs/platform/workload-identity/)):

```javascript
var r = hola.fetch("config", "/v0/configs/3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c", { method: "GET" });
if (r.error || r.statusCode >= 300) {
  console.error("config failed: " + (r.error || r.body));
}
var config = JSON.parse(r.body);
var dbHost = config.entries["database.host"].value;
```

## 4. Delete it

```bash
curl -X DELETE "https://config.hola.cloud/v0/configs/3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

The response is the deleted config.

## Next steps

- [Managing configs](/docs/config/v1/managing-configs/): changing configs and user preferences.
- The [API reference](/docs/config/v1/api-reference/).
