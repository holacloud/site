# Crear Logger

`POST /v1/loggers` crea un logger manual en el proyecto del llamante. Requiere el rol owner.

## Cuerpo de la petición

| Campo | Tipo | Descripción |
|-------|------|-------------|
| `name` | string | Un nombre para el logger |

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "app"}'
```

## Respuesta

`200 OK` con el logger nuevo:

```json
{
  "id": "logger-5f0c2b9e-8f3a-4c41-9d0e-2a7b6c1d3e4f",
  "name": "app",
  "creation_date": "2026-12-20T10:00:00Z",
  "owners": ["user-123"],
  "api_keys": [],
  "usage": {
    "bytes_sent": 0,
    "bytes_received": 0,
    "bytes_filtered": 0,
    "num_ingests": 0,
    "num_filters": 0
  },
  "project_id": "project-123",
  "kind": "manual",
  "archive_limit": 1073741824
}
```

`owners` contiene el usuario detrás de la llamada (el creador de la API key, si es una API key). Es informativo: el acceso va por proyecto.

## Errores

| Estado | Cuándo |
|--------|--------|
| 401 | Sin credenciales |
| 403 | Sin proyecto (`project_required`), o el llamante no es owner (`forbidden`) |
