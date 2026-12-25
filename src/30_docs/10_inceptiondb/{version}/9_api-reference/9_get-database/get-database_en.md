# Get a database

`GET /v1/databases/{databaseId}` · project API key or console

Send the `Api-Key` and `Api-Secret` of a **project** API key ([console](https://console.hola.cloud/) → your project → API keys), or call it from a container with its [own credential](/docs/platform/workload-identity/). The API key of a single database does not work here.

Returns the database. `owners` and `api_keys` (never their secrets) are only for an owner signed in to the console.

```json
{"id":"df355e63-4eb4-45cd-bcef-790755609208","name":"my-app","creation_date":"2026-10-28T05:27:03.539038505Z","owners":["owner-1"],"api_keys":[{"name":"backend","key":"4fdd0267-fded-4d51-b1a2-e7674e02126e","creation_date":"2026-10-28T05:30:12Z"}]}
```
