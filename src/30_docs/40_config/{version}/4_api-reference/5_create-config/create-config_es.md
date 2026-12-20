# Crear config

`POST /v0/configs` crea una config en el proyecto del llamante. El cuerpo es `{"entries": {...}}`; cada entrada tiene `value` (string), `description` e `isSecret`. El servicio fija `id` y `project_id`.

## Autenticación

Owner del proyecto: API key del proyecto, sesión con `X-Project` o credencial de workload. Consulta [Autenticación](/es/docs/config/v1/api-reference/).

## Petición

```bash
curl -X POST "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"entries": {"database.host": {"value": "db.example.com", "description": "Primary database"}, "feature.newCheckout": {"value": "true", "description": "Enable the new checkout"}}}'
```

## Respuesta

`201 Created`:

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
| 500 | El cuerpo no encaja con los tipos (por ejemplo un `value` que no es string, o un cuerpo vacío) |
