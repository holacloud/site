# Actualizar scheduler (PATCH)

`PATCH /schedulers/{scheduler-id}`

Cambia el nombre visible o la descripción de un scheduler. Los campos que no se envían se conservan; una cadena vacía borra un campo. El id no se puede cambiar. Requiere el rol owner (consulta [Autenticación](/es/docs/scheduler/v1/api-reference/)). [`PUT`](/es/docs/scheduler/v1/api-reference/update-scheduler/) hace exactamente lo mismo.

## Cuerpo

| Campo | Tipo | Descripción |
|-------|------|-------------|
| `display_name` | string | Opcional, hasta 128 caracteres |
| `description` | string | Opcional, hasta 512 caracteres |

Envía al menos uno de los dos.

## Ejemplo

```bash
curl -X PATCH "https://scheduler.hola.cloud/schedulers/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"description": "Nightly and hourly jobs"}'
```

Respuesta `200 OK`:

```json
{
  "scheduler": {
    "id": "jobs",
    "project_id": "project-123",
    "ready": true,
    "scheduled": 4,
    "inflight": 1,
    "display_name": "Background jobs",
    "description": "Nightly and hourly jobs",
    "created_at": "2026-12-20T10:00:00Z",
    "updated_at": "2026-12-20T10:30:00Z"
  }
}
```

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `invalid_json` | El cuerpo no es JSON válido |
| 400 | `validation_error` | No se envió ningún campo, o un campo es demasiado largo |
| 404 | `not_found` | El scheduler no existe |
