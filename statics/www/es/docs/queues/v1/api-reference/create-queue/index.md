# Crear Cola

`POST /v1/queues` crea una cola en el proyecto del llamante. Requiere el rol owner.

## Cuerpo de la petición

| Campo | Tipo | Descripción |
|-------|------|-------------|
| `name` | string | Nombre de la cola: no vacío, sin `/`, único en el proyecto |

```bash
curl -X POST "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "jobs"}'
```

## Respuesta

`201 Created` con el cuerpo vacío.

## Errores

| Estado | Cuándo |
|--------|--------|
| 400 | Nombre no válido (`invalid_queue_name`) o JSON mal formado |
| 401 | Sin credenciales |
| 403 | Sin proyecto, o el llamante no es owner |
| 409 | La cola ya existe en el proyecto (`queue_exists`) |
