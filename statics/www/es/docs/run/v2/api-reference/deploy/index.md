# Desplegar

Crea un despliegue nuevo con la imagen del despliegue activo (o la última subida) y la configuración **deseada** actual. Es lo que hace **Deploy changes** en la consola. Subir una imagen también despliega, así que esta llamada solo hace falta para aplicar cambios de configuración.

## Petición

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

## Respuesta

El despliegue en cola:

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

El despliegue pasa por `starting` hasta `running`. El anterior sigue atendiendo hasta que el nuevo acepta conexiones TCP en su puerto interno y se mantiene sano durante `stability_seconds`; si falla, su `status` pasa a `failed` con un `error` y el anterior sigue activo. Síguelo con `GET /api/service` o `GET /api/service/stream`.

| Código | Descripción |
|------|-------------|
| `200` | Despliegue en cola |
| `404` | El servicio no existe |
| `409` | El servicio está suspendido o todavía no tiene imagen |
