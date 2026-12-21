# Crear scheduler

`POST /schedulers`

Crea un scheduler en el proyecto de la credencial. Requiere el rol owner (consulta [Autenticación](/es/docs/scheduler/v1/api-reference/)).

## Cuerpo

| Campo | Tipo | Descripción |
|-------|------|-------------|
| `id` | string | Obligatorio. Hasta 64 letras, dígitos, `-` o `_`. Único en el proyecto |
| `display_name` | string | Opcional, hasta 128 caracteres |
| `description` | string | Opcional, hasta 512 caracteres |

## Ejemplo

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"id": "jobs", "display_name": "Background jobs"}'
```

Respuesta `201 Created`:

```json
{
  "scheduler": {
    "id": "jobs",
    "project_id": "project-123",
    "ready": true,
    "scheduled": 0,
    "inflight": 0,
    "display_name": "Background jobs",
    "created_at": "2026-12-20T10:00:00Z",
    "updated_at": "2026-12-20T10:00:00Z"
  }
}
```

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `invalid_json` | El cuerpo no es JSON válido |
| 400 | `validation_error` | Falta el `id` o no es válido, o un campo de texto es demasiado largo |
| 409 | `conflict` | El proyecto ya tiene un scheduler con ese id |
