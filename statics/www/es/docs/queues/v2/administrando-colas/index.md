# Administrando Colas

## Crear

`POST /v1/queues` con un `name`. El nombre no puede estar vacío ni contener `/`, y es único dentro del proyecto (si no, `409 queue_exists`). Otros proyectos pueden usar el mismo nombre.

```bash
curl -X POST "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "jobs"}'
```

## Listar

`GET /v1/queues` devuelve los nombres de las colas del proyecto:

```bash
curl "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
["jobs", "emails"]
```

## Inspeccionar

`GET /v1/queues/{name}` devuelve los mensajes pendientes (`len`) y cuántos se han escrito y leído desde que arrancó el servicio:

```bash
curl "https://queues.hola.cloud/v1/queues/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"len":3,"name":"jobs","reads":10,"writes":13}
```

`GET /v1/clients` lista los lectores y escritores conectados en este momento. Consulta [Listar Clientes](/es/docs/queues/v1/api-reference/list-clients/).

## Borrar

Borrar todavía no está implementado: `DELETE /v1/queues/{name}` responde `200` pero la cola sigue ahí. Las colas desaparecen cuando el servicio se reinicia.
