# Referencia de la API de Files

URL base: `https://files.hola.cloud`

## Autenticación

Todos los endpoints `/v1` necesitan una credencial del proyecto: las cabeceras de la API key del proyecto (`Api-Key` y `Api-Secret`), una sesión de la consola con `X-Project: <project-id>` o una credencial de workload (`Authorization: Bearer holawl1...`). Leer requiere cualquier identidad del proyecto; crear, subir y borrar requiere el rol owner. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Endpoints

| Método | Ruta | Descripción |
|--------|------|-------------|
| GET | `/v1/buckets` | [Listar buckets](/es/docs/files/v1/api-reference/list-buckets/) |
| POST | `/v1/buckets` | [Crear un bucket](/es/docs/files/v1/api-reference/create-bucket/) |
| GET | `/v1/buckets/{bucket_id}` | [Obtener un bucket](/es/docs/files/v1/api-reference/get-bucket/) |
| DELETE | `/v1/buckets/{bucket_id}` | [Borrar un bucket](/es/docs/files/v1/api-reference/delete-bucket/) |
| GET | `/v1/buckets/{bucket_id}/list/{prefix}` | [Listar archivos](/es/docs/files/v1/api-reference/list-files/) |
| PUT | `/v1/buckets/{bucket_id}/files/{name}` | [Subir un archivo](/es/docs/files/v1/api-reference/upload-file/) |
| GET | `/v1/buckets/{bucket_id}/files/{name}` | [Descargar un archivo](/es/docs/files/v1/api-reference/download-file/) |
| HEAD | `/v1/buckets/{bucket_id}/files/{name}` | [Cabeceras de un archivo](/es/docs/files/v1/api-reference/file-metadata/) |
| DELETE | `/v1/buckets/{bucket_id}/files/{name}` | [Borrar un archivo](/es/docs/files/v1/api-reference/delete-file/) |
| GET | `/version` | Versión del servicio (texto), sin credenciales |
| GET | `/openapi.json` | Especificación OpenAPI, sin credenciales |

`PATCH /v1/buckets/{bucket_id}` está registrado pero no hace nada.

`{name}` y `{prefix}` son el resto de la ruta y pueden contener `/`.

## Objetos

| Campo del bucket | Descripción |
|---|---|
| `id` | `bucket-<uuid>`, generado |
| `project_id` | Proyecto del bucket (vacío en los buckets creados antes de los proyectos) |
| `created_timestamp` | Nanosegundos Unix |
| `owners` | Ids de usuario del creador |
| `name` | Nombre (el `id` si se creó sin nombre) |
| `description` | Descripción |

| Campo del archivo | Descripción |
|---|---|
| `id` | `file-<uuid>`, se conserva cuando el archivo se sustituye |
| `uuid` | Id del contenido guardado; cambia en cada subida |
| `project_id` | Proyecto del bucket |
| `created_timestamp`, `updated_timestamp` | Nanosegundos Unix |
| `owners` | Ids de usuario del creador |
| `status` | `available` una vez subido (`uploading` mientras tanto) |
| `size` | Bytes |
| `name` | Nombre dentro del bucket, como `img/logo.png` |
| `bucket` | Id del bucket |
| `hash_md5`, `hash_sha256` | Hashes del contenido en hexadecimal |
| `mime_type` | Tipo guardado, consulta [Subir un archivo](/es/docs/files/v1/api-reference/upload-file/) |

## Errores

Los errores de autenticación y de permisos usan el formato de la plataforma:

```json
{"error": {"code": "forbidden", "message": "you are not allowed to modify this resource", "hint": "only owners of the project can modify its buckets and files"}}
```

Los demás errores son `{"error": {"name": ..., "message": ...}}`:

```json
{"error": {"name": "NotFound", "message": "Bucket not found"}}
```

| Estado | Error | Causa |
|---|---|---|
| 401 | `unauthenticated` | Sin credencial, o con una no válida |
| 403 | `project_required` | La credencial no tiene proyecto |
| 403 | `forbidden` | No es owner del proyecto (escrituras) |
| 404 | `NotFound` | El bucket no existe o pertenece a otro proyecto |
| 404 | `FileNotFound` | El archivo no existe |
| 409 | | El bucket ya existe |
| 500 | | Nombre o descripción del bucket no válidos, o un error de almacenamiento |
