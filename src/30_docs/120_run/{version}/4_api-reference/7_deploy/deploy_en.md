# Deploy

Creates a new deployment with the image of the active deployment (or the last pushed one) and the current **desired** configuration. It is what **Deploy changes** does in the console. Pushing an image deploys too, so you only need this call to apply configuration changes.

## Request

```http
POST /api/service/deploy
Host: run.hola.cloud
```

```bash
curl -X POST "https://run.hola.cloud/api/service/deploy" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"repository": "project-123/my-app"}'
```

## Response

The queued deployment:

```json
{
  "id": "0b7d2e9c4a1f4e6d8c3b5a7f9e1d2c4b",
  "digest": "sha256:3b5e8c1f0a9d4e7b6c2f1a0d9e8b7c6a5f4e3d2c1b0a9f8e7d6c5b4a3f2e1d0c",
  "reference": "latest",
  "config": {"internal_port": 8080, "cpus": 0.5, "memory_bytes": 536870912, "image_quota_bytes": 0, "env": {"LOG_LEVEL": "debug"}, "files": [], "volumes": [], "startup_timeout_seconds": 60, "stability_seconds": 3, "drain_seconds": 30},
  "status": "queued",
  "error": "",
  "created_at": "2026-12-01T11:00:00Z",
  "started_at": null,
  "container_id": "",
  "target": ""
}
```

The deployment goes through `starting` to `running`. The previous one keeps serving until the new one accepts TCP connections on its internal port and stays healthy for `stability_seconds`; if it fails, its `status` becomes `failed` with an `error` and the previous one stays active. Follow it with `GET /api/service` or `GET /api/service/stream`.

| Code | Description |
|------|-------------|
| `200` | Deployment queued |
| `404` | The service does not exist |
| `409` | The service is suspended, or it has no image yet |
