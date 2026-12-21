# Rollback

Deploys again a previous deployment of the service: its image digest **and** its configuration, which also becomes the desired configuration. The data of the volumes is not restored.

## Request

```http
POST /api/service/rollback
Host: run.hola.cloud
```

Take the `id` of the deployment from the `deployments` of the service (`GET /api/service`).

```bash
curl -X POST "https://run.hola.cloud/api/service/rollback" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"repository": "project-123/my-app", "deployment_id": "9f2c4e1ab7d34c0e8a51f6b2d9e07c13"}'
```

## Response

The new queued deployment, in the same format as [Deploy](/docs/run/v1/api-reference/deploy/). It replaces the active one in the same way: the active deployment keeps serving until the new one is healthy.

| Code | Description |
|------|-------------|
| `200` | Deployment queued |
| `404` | The service or the deployment does not exist |
| `409` | The service is suspended |
