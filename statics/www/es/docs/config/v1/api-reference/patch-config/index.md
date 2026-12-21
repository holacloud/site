# Parchear config

`PATCH /v0/configs/{config_id}` solo acepta `name` y `description`. Se guardan pero no forman parte de la config, así que la respuesta es la config sin cambios: este endpoint no puede cambiar `entries`. Para cambiar un valor, crea una config nueva y borra la antigua.

## Autenticación

Owner del proyecto: API key del proyecto, sesión con `X-Project` o credencial de workload. Consulta [Autenticación](/es/docs/config/v1/api-reference/).

## Petición

```bash
curl -X PATCH "https://config.hola.cloud/v0/configs/3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "backend", "description": "Settings of the backend"}'
```

## Respuesta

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
| 400 | Cuerpo JSON mal formado |
| 401 | `unauthenticated`: sin credencial válida |
| 403 | `project_required`: la credencial no tiene proyecto |
| 403 | `forbidden`: no es owner del proyecto |
| 404 | `NotFound`: la config no existe o pertenece a otro proyecto |
