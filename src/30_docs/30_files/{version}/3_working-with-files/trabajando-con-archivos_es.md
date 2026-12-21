# Trabajando con archivos

Un archivo se identifica por su nombre después de `/files/`. Los nombres pueden contener `/` (`img/logo.png`), pero no hay directorios reales: listar filtra los nombres por el prefijo después de `/list/`. Los nombres se decodifican como URL, así que `my%20file.txt` es `my file.txt`.

Cualquier identidad del proyecto puede descargar y listar archivos; subir y borrar requiere el rol owner (`403 forbidden`).

## Sube un archivo

El cuerpo se guarda tal cual (no es un formulario multipart):

```bash
curl -X PUT "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary @logo.png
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

- Subir un nombre que ya existe sustituye su contenido y conserva su `id` y su `created_timestamp`. Quien lo lea recibe la versión antigua o la nueva, nunca una mezcla.
- `mime_type` se elige por la extensión, después por el `Content-Type` de la petición (salvo `application/octet-stream`, `application/x-www-form-urlencoded` y `multipart/form-data`) y después por los primeros bytes del contenido.

## Descarga un archivo

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -o logo.png
```

La respuesta lleva `Content-Type` (por la extensión o, si no, el `mime_type` guardado), `Content-Length`, `ETag` (el SHA-256 del contenido) y `Last-Modified`, además de `Content-Security-Policy: sandbox` y `X-Content-Type-Options: nosniff`. Las peticiones condicionales responden `304` y las peticiones `Range`, `206`:

```bash
curl -i "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H 'If-None-Match: "9b1d4e7a2c5f8e0b3a6d9c2f5e8b1a4d7c0f3e6b9a2d5c8f1e4b7a0d3c6f9e2b"'
```

## Obtén los metadatos de un archivo

`?metadata` devuelve el objeto del archivo en lugar de su contenido:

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

`HEAD` devuelve las cabeceras de una descarga sin el cuerpo:

```bash
curl -I "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Lista archivos

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/list/img/" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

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

## Borra un archivo

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

La respuesta es `200` con el cuerpo vacío; un archivo que no existe responde `404`.

Para servir los archivos de un bucket como web, consulta [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/).
