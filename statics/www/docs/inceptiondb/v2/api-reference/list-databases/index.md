# List databases

`GET /v1/databases` · project API key or console

Send the `Api-Key` and `Api-Secret` of a **project** API key ([console](https://console.hola.cloud/) → your project → API keys), or call it from a container with its [own credential](/docs/platform/workload-identity/). The API key of a single database does not work here.

Returns the databases of the project.

```json
[{"id":"df355e63-4eb4-45cd-bcef-790755609208","name":"my-app","owners_length":1}]
```
