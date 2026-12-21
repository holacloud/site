# Delete Queue

`DELETE /v1/queues/{name}` is not implemented yet: it needs the owner role and answers `200` with the string `"delete queue"`, but the queue and its messages stay. Queues disappear when the service restarts.

```bash
curl -X DELETE "https://queues.hola.cloud/v1/queues/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
"delete queue"
```
