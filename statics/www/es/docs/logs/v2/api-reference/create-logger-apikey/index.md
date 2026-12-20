# Crear API Key del Logger

> Obsoleto: usa las [API keys del proyecto](/es/docs/plataforma/identidad/), que funcionan con todos los loggers del proyecto y con todos los servicios.

`POST /v1/loggers/{id}/apiKeys` crea una key que da acceso completo (leer, ingerir y gestionar) a un solo logger. Requiere el rol owner.

```bash
curl -X POST "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/apiKeys" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "ci"}'
```

## Respuesta

El `secret` solo se devuelve una vez:

```json
{
  "name": "ci",
  "key": "3b9f6c2e-1d4a-4f0b-9c8e-7a6d5e4f3a2b",
  "secret": "9e8d7c6b-5a4f-4e3d-8c2b-1a0f9e8d7c6b",
  "creation_date": "2026-12-20T10:00:00Z"
}
```

Envíala como una key del proyecto, en `Api-Key` y `Api-Secret`, a los endpoints de ese logger.

## Errores

| Estado | Cuándo |
|--------|--------|
| 401 | Sin credenciales |
| 403 | El logger pertenece a otro proyecto, o el llamante no es owner |
