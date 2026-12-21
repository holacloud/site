# Borrar API Key del Logger

> Obsoleto: usa las [API keys del proyecto](/es/docs/plataforma/identidad/).

`DELETE /v1/loggers/{id}/apiKeys/{apiKey}` elimina una API key del logger. `{apiKey}` es la `key` del par. Requiere el rol owner.

```bash
curl -X DELETE "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/apiKeys/3b9f6c2e-1d4a-4f0b-9c8e-7a6d5e4f3a2b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

`204 No Content`, también si la key no existía.

## Errores

| Estado | Cuándo |
|--------|--------|
| 401 | Sin credenciales |
| 403 | El logger pertenece a otro proyecto, o el llamante no es owner |
