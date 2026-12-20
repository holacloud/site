# Añadir Owner del Logger

> Obsoleto: el acceso a los loggers va por proyecto. Añade a las personas al proyecto.

`POST /v1/loggers/{id}/owners` añade un id de usuario a los `owners` del logger. Los owners solo dan acceso a los loggers creados antes de que existieran los proyectos (sin `project_id`); en un logger de un proyecto la lista es informativa. Requiere el rol owner.

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/owners" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"user_id": "user-456"}'
```

## Respuesta

`204 No Content`, también si el usuario ya era owner.

## Errores

| Estado | Cuándo |
|--------|--------|
| 401 | Sin credenciales |
| 403 | El logger pertenece a otro proyecto, o el llamante no es owner |
