# Descargar archivo

`GET /v1/buckets/{bucket_id}/files/{name}` devuelve el contenido de un archivo, o sus metadatos con `?metadata`.

## Autenticación

Cualquier identidad del proyecto. Consulta [Autenticación](/es/docs/files/v1/api-reference/).

## Parámetros de ruta

| Parámetro | Descripción |
|-----------|-------------|
| `bucket_id` | Id del bucket |
| `name` | Nombre del archivo, el resto de la ruta; puede contener `/` |

## Petición

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -o logo.png
```

## Respuesta

El cuerpo es el contenido del archivo, con `Content-Type` (por la extensión o, si no, el `mime_type` guardado), `Content-Length`, `ETag` (el SHA-256 del contenido), `Last-Modified`, `Content-Security-Policy: sandbox` y `X-Content-Type-Options: nosniff`. `If-None-Match` e `If-Modified-Since` responden `304`; `Range` responde `206`.

Con `?metadata`, la respuesta es el objeto del archivo:

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png?metadata" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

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
| 404 | `NotFound`: el bucket no existe o pertenece a otro proyecto |
| 404 | `FileNotFound`: el archivo no existe |
| 500 | Error de almacenamiento |
