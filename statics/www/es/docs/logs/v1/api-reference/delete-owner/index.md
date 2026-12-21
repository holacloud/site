# Quitar Owner del Logger

> Obsoleto: el acceso a los loggers va por proyecto.

`DELETE /v1/loggers/{id}/owners/{ownerId}` quita un id de usuario de los `owners` del logger. Requiere el rol owner. Un usuario no puede quitarse a sí mismo.

```bash
curl -X DELETE "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/owners/user-456" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

`204 No Content`, también si el usuario no era owner.

## Errores

| Estado | Cuándo |
|--------|--------|
| 401 | Sin credenciales |
| 403 | El logger pertenece a otro proyecto, o el llamante no es owner |
| 500 | El llamante intentó quitarse a sí mismo |
