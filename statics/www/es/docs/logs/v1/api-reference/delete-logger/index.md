# Borrar Logger

`DELETE /v1/loggers/{id}` borra un logger manual, sus logs y su archivo. Requiere el rol owner. El logger del proyecto no se puede borrar.

```bash
curl -X DELETE "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

`200 OK` con el logger borrado (los mismos campos que en [Obtener Logger](/es/docs/logs/v1/api-reference/get-logger/)).

## Errores

| Estado | Cuándo |
|--------|--------|
| 401 | Sin credenciales |
| 403 | El logger pertenece a otro proyecto, el llamante no es owner, o es el logger del proyecto |
