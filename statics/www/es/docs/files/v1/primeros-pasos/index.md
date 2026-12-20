# Primeros pasos

Esta guía crea un bucket, sube un archivo, lo lista y lo descarga, y después lo limpia todo. Necesitas una API key del proyecto: créala en la consola (**project > API keys**) y guárdala en dos variables de entorno.

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

## 1. Crea un bucket

```bash
curl -X POST "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "assets", "description": "Static assets of my app"}'
```

```json
{
  "id": "bucket-550e8400-e29b-41d4-a716-446655440000",
  "project_id": "project-123",
  "created_timestamp": 1782045600000000000,
  "owners": ["user-123"],
  "name": "assets",
  "description": "Static assets of my app"
}
```

El `id` se genera; úsalo en las siguientes peticiones. El bucket pertenece al proyecto de la API key, y `owners` contiene el usuario que creó la key.

## 2. Sube un archivo

El cuerpo del `PUT` es el contenido del archivo, y la ruta después de `/files/` es su nombre.

```bash
curl -X PUT "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/hello.txt" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: text/plain" \
  --data-binary "Hello, HolaCloud Files!"
```

```json
{
  "id": "file-9f0b7b3c-1d2e-4a5f-8b9c-0123456789ab",
  "uuid": "9f0b7b3c-1d2e-4a5f-8b9c-0123456789ab",
  "project_id": "project-123",
  "created_timestamp": 1782045660000000000,
  "updated_timestamp": 1782045660000000000,
  "owners": ["user-123"],
  "status": "available",
  "size": 23,
  "name": "hello.txt",
  "bucket": "bucket-550e8400-e29b-41d4-a716-446655440000",
  "hash_md5": "6b2777fd4d4a919c51e742941ebc9fde",
  "hash_sha256": "bfc39ccbd19f084a41654cf183199d820c49e33556fa549108dd6c299fa1b957",
  "mime_type": "text/plain; charset=utf-8"
}
```

## 3. Lista los archivos

La ruta después de `/list/` es un prefijo; `/list/` a secas lista todos los archivos del bucket.

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/list/" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
[
  {
    "bucket": "bucket-550e8400-e29b-41d4-a716-446655440000",
    "created_timestamp": 1782045660000000000,
    "hash_md5": "6b2777fd4d4a919c51e742941ebc9fde",
    "hash_sha256": "bfc39ccbd19f084a41654cf183199d820c49e33556fa549108dd6c299fa1b957",
    "id": "file-9f0b7b3c-1d2e-4a5f-8b9c-0123456789ab",
    "mime_type": "text/plain; charset=utf-8",
    "name": "hello.txt",
    "owners": ["user-123"],
    "project_id": "project-123",
    "size": 23,
    "status": "available",
    "updated_timestamp": 1782045660000000000
  }
]
```

## 4. Descarga el archivo

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/hello.txt" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```
Hello, HolaCloud Files!
```

## 5. Limpia

Borra el archivo y después el bucket (borrar un bucket no borra sus archivos):

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/hello.txt" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Siguientes pasos

- [Administrando buckets](/es/docs/files/v1/administrando-buckets/) y [Trabajando con archivos](/es/docs/files/v1/trabajando-con-archivos/).
- Publica un bucket como web en tu propio host: [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/).
- La [referencia de la API](/es/docs/files/v1/api-reference/).
