# Files

HolaCloud Files ofrece una API REST para almacenar archivos en buckets. Los buckets agrupan archivos, y cada archivo se identifica por la ruta después de `/files/` o se filtra por prefijo después de `/list/`.

## Autenticación

Las peticiones llegan a través de Glue, que verifica la credencial y reenvía una identidad firmada. Usa una API key del proyecto en todos los endpoints `/v1`:

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Los buckets pertenecen al proyecto del llamante (`project_id`), y los archivos pertenecen al proyecto de su bucket. Cualquier miembro del proyecto puede leerlos, y los owners pueden modificarlos. Los buckets creados antes de los proyectos siguen disponibles para los usuarios de sus `owners`, con una sesión. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

## Subidas, descargas y webs

- Subir un archivo con el nombre de uno existente sustituye su contenido.
- El `mime_type` guardado se elige por la extensión (`.html`, `.js`, `.css`, `.svg`, `.json`, `.wasm`...), después por el `Content-Type` enviado por el cliente y después por los primeros bytes.
- `GET` y `HEAD` de un archivo responden con `Content-Type`, `Content-Length`, `ETag` y `Last-Modified`, y admiten `If-None-Match`/`If-Modified-Since` (`304`) y `Range` (`206`).
- Las descargas desde `files.hola.cloud` llevan `Content-Security-Policy: sandbox`: una página HTML subida no puede ejecutar scripts ahí. Para publicar una web desde un bucket, sírvela en tu propio host con un router `static` de Glue. Consulta [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/).

## Modelo de Datos

Campos de bucket: `id`, `project_id`, `created_timestamp`, `owners`, `name`, `description`.

Campos de file: `id`, `uuid`, `created_timestamp`, `updated_timestamp`, `owners`, `status`, `size`, `name`, `bucket`, `hash_md5`, `hash_sha256`, `mime_type`.

## Referencia API

Todos los endpoints usan la URL base `https://files.hola.cloud`.

| Método | Ruta | Descripción |
|--------|------|-------------|
| GET | `/v1/buckets` | Lista los buckets del proyecto del llamante |
| POST | `/v1/buckets` | Crea un bucket |
| GET | `/v1/buckets/{bucket_id}` | Obtiene detalles de un bucket |
| PATCH | `/v1/buckets/{bucket_id}` | No implementado |
| DELETE | `/v1/buckets/{bucket_id}` | Elimina un bucket |
| GET | `/v1/buckets/{bucket_id}/list/*` | Lista archivos, con filtro opcional por prefijo |
| PUT | `/v1/buckets/{bucket_id}/files/*` | Sube un archivo |
| GET | `/v1/buckets/{bucket_id}/files/*` | Descarga un archivo o devuelve metadata JSON con `?metadata` |
| DELETE | `/v1/buckets/{bucket_id}/files/*` | Elimina un archivo |
| HEAD | `/v1/buckets/{bucket_id}/files/*` | Devuelve headers del archivo |
