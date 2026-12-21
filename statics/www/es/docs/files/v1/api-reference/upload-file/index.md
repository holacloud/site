# Subir archivo

`PUT /v1/buckets/{bucket_id}/files/{name}` guarda el cuerpo de la petición como contenido del archivo. Subir un nombre que ya existe sustituye su contenido y conserva su `id` y su `created_timestamp`.

## Autenticación

Owner del proyecto. Consulta [Autenticación](/es/docs/files/v1/api-reference/).

## Parámetros de ruta

| Parámetro | Descripción |
|-----------|-------------|
| `bucket_id` | Id del bucket |
| `name` | Nombre del archivo, el resto de la ruta; puede contener `/` |

El cuerpo es el contenido tal cual, no un formulario multipart. `mime_type` se elige por la extensión de `name`, después por el `Content-Type` de la petición (salvo `application/octet-stream`, `application/x-www-form-urlencoded` y `multipart/form-data`) y después por los primeros bytes del contenido.

## Petición

```bash
curl -X PUT "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary @logo.png
```

## Respuesta

```json
{
  "id": "file-2c7e5a1b-8d4f-4e3a-9b6c-5d8e7f9a0b1c",
  "uuid": "2c7e5a1b-8d4f-4e3a-9b6c-5d8e7f9a0b1c",
  "project_id": "project-123",
  "created_timestamp": 1782045720000000000,
  "updated_timestamp": 1782045720000000000,
  "owners": ["user-123"],
  "status": "available",
  "size": 24576,
  "name": "img/logo.png",
  "bucket": "bucket-550e8400-e29b-41d4-a716-446655440000",
  "hash_md5": "3f2a9c0d7b1e4f6a8c5d2e9b0a7f1c34",
  "hash_sha256": "9b1d4e7a2c5f8e0b3a6d9c2f5e8b1a4d7c0f3e6b9a2d5c8f1e4b7a0d3c6f9e2b",
  "mime_type": "image/png"
}
```

## Errores

| Estado | Descripción |
|--------|-------------|
| 401 | `unauthenticated`: sin credencial válida |
| 403 | `forbidden`: no es owner del proyecto |
| 404 | `NotFound`: el bucket no existe o pertenece a otro proyecto |
| 500 | Error de almacenamiento |
