# Rollback

Vuelve a desplegar un despliegue anterior del servicio: el digest de su imagen **y** su configuración, que pasa también a ser la configuración deseada. Los datos de los volúmenes no se restauran.

## Petición

```http
POST /api/service/rollback
Host: run.hola.cloud
```

Toma el `id` del despliegue de los `deployments` del servicio (`GET /api/service`).

```bash
curl -X POST "https://run.hola.cloud/api/service/rollback" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"repository": "project-123/my-app", "deployment_id": "9f2c4e1ab7d34c0e8a51f6b2d9e07c13"}'
```

## Respuesta

El nuevo despliegue en cola, con el mismo formato que en [Desplegar](/es/docs/run/v1/api-reference/deploy/). Sustituye al activo de la misma forma: el despliegue activo sigue atendiendo hasta que el nuevo está sano.

| Código | Descripción |
|------|-------------|
| `200` | Despliegue en cola |
| `404` | El servicio o el despliegue no existe |
| `409` | El servicio está suspendido |
