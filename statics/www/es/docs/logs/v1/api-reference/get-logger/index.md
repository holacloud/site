# Obtener Logger

`GET /v1/loggers/{id}` devuelve un logger del proyecto del llamante. También funciona con un logger bloqueado por la plataforma, para ver `banned`.

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

```json
{
  "id": "logger-5f0c2b9e-8f3a-4c41-9d0e-2a7b6c1d3e4f",
  "name": "app",
  "creation_date": "2026-12-20T10:00:00Z",
  "owners": ["user-123"],
  "api_keys": [],
  "usage": {
    "bytes_sent": 11,
    "bytes_received": 17,
    "bytes_filtered": 17,
    "num_ingests": 1,
    "num_filters": 1
  },
  "project_id": "project-123",
  "kind": "manual",
  "archive_limit": 1073741824,
  "archive": {
    "bytes": 0,
    "limit": 1073741824,
    "blocks": 0
  }
}
```

| Campo | Descripción |
|-------|-------------|
| `kind` | `project` (el logger del proyecto) o `manual` |
| `usage` | Bytes y peticiones desde que se creó el logger |
| `archive_limit` | Bytes de archivo que se guardan en disco |
| `archive` | Archivo en uso: bytes y número de bloques |
| `banned` | Solo aparece si la plataforma bloqueó el logger: `date`, `reason`, `by` |
| `owners`, `api_keys` | Acceso por logger, obsoleto |

## Errores

| Estado | Cuándo |
|--------|--------|
| 401 | Sin credenciales |
| 403 | El logger pertenece a otro proyecto |
