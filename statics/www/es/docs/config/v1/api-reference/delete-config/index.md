# Borrar config

`DELETE /v0/configs/{config_id}` borra una config del proyecto del llamante.

## Autenticación

Owner del proyecto: API key del proyecto, sesión con `X-Project` o credencial de workload. Consulta [Autenticación](/es/docs/config/v1/api-reference/).

## Petición

```bash
curl -X DELETE "https://config.hola.cloud/v0/configs/3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

`200` con la config borrada:

```json
{
  "id": "3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c",
  "project_id": "project-123",
  "entries": {
    "database.host": {"description": "Primary database", "value": "db.example.com", "isSecret": false},
    "feature.newCheckout": {"description": "Enable the new checkout", "value": "true", "isSecret": false}
  }
}
```

## Errores

| Estado | Descripción |
|--------|-------------|
| 401 | `unauthenticated`: sin credencial válida |
| 403 | `project_required`: la credencial no tiene proyecto |
| 403 | `forbidden`: no es owner del proyecto |
| 404 | `NotFound`: la config no existe o pertenece a otro proyecto |
