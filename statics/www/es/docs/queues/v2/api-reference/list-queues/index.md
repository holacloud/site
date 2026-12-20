# Listar Colas

`GET /v1/queues` devuelve los nombres de las colas del proyecto del llamante, sin un orden concreto.

```bash
curl "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

```json
["jobs", "emails"]
```

Un proyecto sin colas recibe `[]`.
