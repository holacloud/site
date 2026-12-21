# Listar schedulers

`GET /schedulers`

Lista los schedulers del proyecto, ordenados por id. Requiere una credencial del proyecto (consulta [Autenticación](/es/docs/scheduler/v1/api-reference/)).

## Parámetros de consulta

| Parámetro | Descripción |
|-----------|-------------|
| `search` (o `q`) | Opcional. Deja los schedulers cuyo id, nombre visible o descripción contiene el texto (sin distinguir mayúsculas) |

## Ejemplo

```bash
curl "https://scheduler.hola.cloud/schedulers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Respuesta `200 OK`:

```json
{
  "default_scheduler_id": "default",
  "schedulers": [
    {
      "id": "default",
      "project_id": "project-123",
      "ready": true,
      "scheduled": 0,
      "inflight": 0,
      "created_at": "2026-12-20T09:00:00Z",
      "updated_at": "2026-12-20T09:00:00Z"
    },
    {
      "id": "jobs",
      "project_id": "project-123",
      "ready": true,
      "scheduled": 4,
      "inflight": 1,
      "display_name": "Background jobs",
      "created_at": "2026-12-20T10:00:00Z",
      "updated_at": "2026-12-20T10:00:00Z"
    }
  ]
}
```

El scheduler `default` del proyecto se crea la primera vez que se lista o se usa.
