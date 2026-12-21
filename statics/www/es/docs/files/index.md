# Files

Files guarda archivos en **buckets**. Un bucket pertenece a un proyecto, y cada archivo se identifica por su nombre dentro del bucket, una ruta como `img/logo.png`. La API está en `https://files.hola.cloud`; un bucket también se puede publicar como web en tu propio host.

## Autenticación

Todos los endpoints `/v1` necesitan una credencial del proyecto, que Glue verifica antes de reenviar la petición: una API key del proyecto, una sesión de la consola con `X-Project: <project-id>` o la credencial de workload de una lambda o un contenedor.

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

- Los buckets pertenecen al proyecto de la credencial que los crea (`project_id`). Los archivos pertenecen al proyecto de su bucket.
- Cualquier identidad del proyecto puede leer buckets y archivos. Crear buckets, subir y borrar requiere el rol owner (hoy todos los miembros y todas las API keys del proyecto son owners); si no, `403 forbidden`.
- Los buckets de otros proyectos responden `404`. Una credencial sin proyecto recibe `403 project_required`.
- Los buckets creados antes de los proyectos siguen disponibles para los usuarios de sus `owners`, con una sesión y sin `X-Project`.

Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

## Subidas, descargas y webs

- Un archivo se sube con `PUT` y el contenido tal cual como cuerpo. Subir un nombre que ya existe sustituye su contenido.
- El `mime_type` guardado se elige por la extensión (`.html`, `.js`, `.css`, `.svg`, `.json`, `.wasm`...), después por el `Content-Type` enviado por el cliente y después por los primeros bytes.
- `GET` y `HEAD` de un archivo responden con `Content-Type`, `Content-Length`, `ETag` y `Last-Modified`, y admiten `If-None-Match`/`If-Modified-Since` (`304`) y `Range` (`206`).
- Las descargas desde `files.hola.cloud` llevan `Content-Security-Policy: sandbox`: una página HTML subida no puede ejecutar scripts ahí. Para publicar una web desde un bucket, sírvela en tu propio host con un router `static`. Consulta [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/).

## Modelo de datos

Bucket: `id`, `project_id`, `created_timestamp`, `owners`, `name`, `description`.

Archivo: `id`, `uuid`, `project_id`, `created_timestamp`, `updated_timestamp`, `owners`, `status`, `size`, `name`, `bucket`, `hash_md5`, `hash_sha256`, `mime_type`.

Los timestamps son nanosegundos Unix. `owners` contiene el usuario que hay detrás de la credencial que creó el recurso (para una API key, el usuario que creó la key).

## API

| Método | Ruta | Descripción |
|--------|------|-------------|
| GET | `/v1/buckets` | Lista los buckets del proyecto |
| POST | `/v1/buckets` | Crea un bucket |
| GET | `/v1/buckets/{bucket_id}` | Obtiene un bucket |
| DELETE | `/v1/buckets/{bucket_id}` | Borra un bucket |
| GET | `/v1/buckets/{bucket_id}/list/{prefix}` | Lista los archivos cuyo nombre empieza por `prefix` |
| PUT | `/v1/buckets/{bucket_id}/files/{name}` | Sube o sustituye un archivo |
| GET | `/v1/buckets/{bucket_id}/files/{name}` | Descarga un archivo, o su JSON con `?metadata` |
| HEAD | `/v1/buckets/{bucket_id}/files/{name}` | Las cabeceras de una descarga, sin cuerpo |
| DELETE | `/v1/buckets/{bucket_id}/files/{name}` | Borra un archivo |
| GET | `/version`, `/openapi.json` | Versión del servicio y especificación OpenAPI, sin credenciales |

`PATCH /v1/buckets/{bucket_id}` está registrado pero no hace nada: todavía no se pueden renombrar buckets.

Empieza por [Primeros pasos](/es/docs/files/v1/primeros-pasos/) o ve a la [referencia de la API](/es/docs/files/v1/api-reference/).
