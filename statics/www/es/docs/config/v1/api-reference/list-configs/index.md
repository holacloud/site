# Listar configs

`GET /v0/configs` devuelve todas las configs del proyecto del llamante.

## Autenticación

Cualquier identidad del proyecto: API key del proyecto, sesión con `X-Project` o credencial de workload. Consulta [Autenticación](/es/docs/config/v1/api-reference/).

## Petición

```bash
curl "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

```json
[
  {
    "id": "3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c",
    "project_id": "project-123",
    "entries": {
      "database.host": {"description": "Primary database", "value": "db.example.com", "isSecret": false},
      "feature.newCheckout": {"description": "Enable the new checkout", "value": "true", "isSecret": false}
    }
  }
]
```

## Errores

| Estado | Descripción |
|--------|-------------|
| 401 | `unauthenticated`: sin credencial válida |
| 403 | `project_required`: la credencial no tiene proyecto |
