# Borrar scheduler

`DELETE /schedulers/{scheduler-id}`

Borra un scheduler del proyecto y descarta todas sus tareas, programadas y en curso. Requiere el rol owner (consulta [Autenticación](/es/docs/scheduler/v1/api-reference/)).

## Ejemplo

```bash
curl -X DELETE "https://scheduler.hola.cloud/schedulers/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Respuesta: `204 No Content`.

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `validation_error` | Id no válido, o un intento de borrar el scheduler `default` |
| 404 | `not_found` | El proyecto no tiene ningún scheduler con ese id |
