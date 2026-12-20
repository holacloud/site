# Listar buckets

`GET /v1/buckets` devuelve los buckets del proyecto del llamante. `created_h` es `created_timestamp` como fecha.

## Autenticación

Cualquier identidad del proyecto. Consulta [Autenticación](/es/docs/files/v1/api-reference/).

## Petición

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

```json
[
  {
    "created_h": "2026-06-21T12:40:00Z",
    "created_timestamp": 1782045600000000000,
    "description": "Static assets of my app",
    "id": "bucket-550e8400-e29b-41d4-a716-446655440000",
    "name": "assets",
    "owners": ["user-123"],
    "project_id": "project-123"
  }
]
```

## Errores

| Estado | Descripción |
|--------|-------------|
| 401 | `unauthenticated`: sin credencial válida |
| 403 | `project_required`: la credencial no tiene proyecto |
| 500 | Error de almacenamiento |
