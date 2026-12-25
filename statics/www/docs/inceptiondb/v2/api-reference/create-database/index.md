# Create a database

`POST /v1/databases` · project API key or console

Send the `Api-Key` and `Api-Secret` of a **project** API key ([console](https://console.hola.cloud/) → your project → API keys), or call it from a container with its [own credential](/docs/platform/workload-identity/). The API key of a single database does not work here.

| Body field | Type | Meaning |
|---|---|---|
| `name` | string | Name of the database. |

Request body:

```json
{"name": "my-app"}
```

Response `201 Created`. The `id` is the value of `INCEPTIONDB_DATABASE`:

```json
{"id":"df355e63-4eb4-45cd-bcef-790755609208","name":"my-app","creation_date":"2026-10-28T05:27:03.539038505Z"}
```
