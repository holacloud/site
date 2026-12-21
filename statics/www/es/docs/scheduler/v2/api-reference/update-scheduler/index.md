# Actualizar scheduler (PUT)

`PUT /schedulers/{scheduler-id}`

Es el mismo handler que [`PATCH`](/es/docs/scheduler/v1/api-reference/patch-scheduler/): cambia solo los campos que envías (`display_name`, `description`) y conserva los demás. Requiere el rol owner (consulta [Autenticación](/es/docs/scheduler/v1/api-reference/)).

## Ejemplo

```bash
curl -X PUT "https://scheduler.hola.cloud/schedulers/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"display_name": "Jobs", "description": ""}'
```

Respuesta `200 OK` con `{"scheduler": {...}}`, como `PATCH`.

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `invalid_json` | El cuerpo no es JSON válido |
| 400 | `validation_error` | No se envió ningún campo, o un campo es demasiado largo |
| 404 | `not_found` | El scheduler no existe |
