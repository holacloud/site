# Cabeceras de un archivo

`HEAD /v1/buckets/{bucket_id}/files/{name}` devuelve las cabeceras de una descarga, sin el cuerpo.

## Autenticación

Cualquier identidad del proyecto. Consulta [Autenticación](/es/docs/files/v1/api-reference/).

## Parámetros de ruta

| Parámetro | Descripción |
|-----------|-------------|
| `bucket_id` | Id del bucket |
| `name` | Nombre del archivo, el resto de la ruta; puede contener `/` |

## Petición

```bash
curl -I "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

```http
HTTP/1.1 200 OK
Accept-Ranges: bytes
Content-Length: 24576
Content-Security-Policy: sandbox
Content-Type: image/png
Etag: "9b1d4e7a2c5f8e0b3a6d9c2f5e8b1a4d7c0f3e6b9a2d5c8f1e4b7a0d3c6f9e2b"
Last-Modified: Sun, 21 Jun 2026 12:42:00 GMT
X-Content-Type-Options: nosniff
```

## Errores

| Estado | Descripción |
|--------|-------------|
| 401 | `unauthenticated`: sin credencial válida |
| 404 | `NotFound`: el bucket no existe o pertenece a otro proyecto |
| 404 | `FileNotFound`: el archivo no existe |
