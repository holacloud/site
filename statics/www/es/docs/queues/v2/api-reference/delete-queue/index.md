# Borrar Cola

`DELETE /v1/queues/{name}` todavía no está implementado: requiere el rol owner y responde `200` con el string `"delete queue"`, pero la cola y sus mensajes siguen ahí. Las colas desaparecen cuando el servicio se reinicia.

```bash
curl -X DELETE "https://queues.hola.cloud/v1/queues/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
"delete queue"
```
