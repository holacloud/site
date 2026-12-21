# Obtener Cola

`GET /v1/queues/{name}` devuelve una cola del proyecto del llamante.

```bash
curl "https://queues.hola.cloud/v1/queues/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

```json
{"len":3,"name":"jobs","reads":10,"writes":13}
```

| Campo | Descripción |
|-------|-------------|
| `name` | Nombre de la cola |
| `len` | Mensajes pendientes de leer |
| `writes` | Mensajes escritos desde que arrancó el servicio |
| `reads` | Mensajes leídos desde que arrancó el servicio |

## Errores

| Estado | Cuándo |
|--------|--------|
| 401 | Sin credenciales |
| 403 | Sin proyecto |
| 404 | El proyecto no tiene ninguna cola con ese nombre |
