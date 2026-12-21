# Stop and Resume

## Suspend a service

```http
POST /api/service/stop
Host: run.hola.cloud
```

The emergency stop: the service stops receiving traffic, its containers are removed and new pushes and deployments are refused (`409`) until it is resumed. Images, configuration and volumes are kept.

```bash
curl -X POST "https://run.hola.cloud/api/service/stop" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"repository": "project-123/my-app"}'
```

Returns the service with `"suspended": true`, no `active_deployment_id`, and its running or pending deployments `stopped`.

## Resume a service

```http
POST /api/service/resume
Host: run.hola.cloud
```

```bash
curl -X POST "https://run.hola.cloud/api/service/resume" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"repository": "project-123/my-app"}'
```

Returns the service with `"suspended": false`. Resuming does not start a container: [deploy](/docs/run/v1/api-reference/deploy/) or push an image to serve traffic again.
