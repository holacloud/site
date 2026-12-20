# Detener y reactivar

## Suspender un servicio

```http
POST /api/service/stop
Host: run.hola.cloud
```

La parada de emergencia: el servicio deja de recibir tráfico, se eliminan sus contenedores y se rechazan los nuevos pushes y despliegues (`409`) hasta que se reactive. Las imágenes, la configuración y los volúmenes se conservan.

```bash
curl -X POST "https://run.hola.cloud/api/service/stop" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"repository": "project-123/my-app"}'
```

Devuelve el servicio con `"suspended": true`, sin `active_deployment_id` y con sus despliegues en ejecución o pendientes en `stopped`.

## Reactivar un servicio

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

Devuelve el servicio con `"suspended": false`. Reactivar no arranca ningún contenedor: [despliega](/es/docs/run/v1/api-reference/deploy/) o sube una imagen para volver a servir tráfico.
