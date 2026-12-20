# Listar archivos

`GET /v1/buckets/{bucket_id}/list/{prefix}` devuelve los archivos de un bucket cuyo nombre empieza por `prefix`. `/list/` los devuelve todos.

## Autenticación

Cualquier identidad del proyecto. Consulta [Autenticación](/es/docs/files/v1/api-reference/).

## Parámetros de ruta

| Parámetro | Descripción |
|-----------|-------------|
| `bucket_id` | Id del bucket |

## Petición

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/list/img/" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

```json
[
  {
    "bucket": "bucket-550e8400-e29b-41d4-a716-446655440000",
    "created_timestamp": 1782045720000000000,
    "hash_md5": "3f2a9c0d7b1e4f6a8c5d2e9b0a7f1c34",
    "hash_sha256": "9b1d4e7a2c5f8e0b3a6d9c2f5e8b1a4d7c0f3e6b9a2d5c8f1e4b7a0d3c6f9e2b",
    "id": "file-2c7e5a1b-8d4f-4e3a-9b6c-5d8e7f9a0b1c",
    "mime_type": "image/png",
    "name": "img/logo.png",
    "owners": ["user-123"],
    "project_id": "project-123",
    "size": 24576,
    "status": "available",
    "updated_timestamp": 1782045720000000000
  }
]
```

## Errores

| Estado | Descripción |
|--------|-------------|
| 401 | `unauthenticated`: sin credencial válida |
| 404 | `NotFound`: el bucket no existe o pertenece a otro proyecto |
| 500 | Error de almacenamiento |
