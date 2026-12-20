# Registry Docker

Run incluye los endpoints de Docker Registry v2 que usan `docker push` y `docker pull`, en `run.hola.cloud`. Tu servicio es un repositorio `<project-id>/<app>`, y un push completo de cualquier tag lo despliega.

## Login

Usa una API key del proyecto como usuario y contraseña:

```bash
docker login run.hola.cloud -u "$HOLA_API_KEY" -p "$HOLA_API_SECRET"
```

Glue valida la key y reenvía a Run la identidad de su proyecto. Esa identidad solo puede hacer push y pull de repositorios que empiezan por su project id: los demás responden `403` (`DENIED`). El push necesita el rol owner.

## Push y pull

```bash
docker build --push -t run.hola.cloud/project-123/my-app:latest .
docker pull run.hola.cloud/project-123/my-app:latest
```

El primer push crea el servicio `project-123/my-app` en el proyecto. Cada imagen se conserva hasta que la borres (en la consola o con `DELETE /api/service/image`); la cuota de imágenes del servicio (`image_quota_bytes`) limita el espacio que ocupan. El push a un servicio suspendido se rechaza.

## Endpoints

| Método | Ruta | Descripción |
|--------|------|-------------|
| `GET` | `/v2/` | Comprobación de versión de la API (`Docker-Distribution-API-Version: registry/2.0`) |
| `HEAD` | `/v2/<repository>/blobs/<digest>` | Comprueba si existe un blob |
| `GET` | `/v2/<repository>/blobs/<digest>` | Descarga un blob |
| `POST` | `/v2/<repository>/blobs/uploads/` | Inicia la subida de un blob |
| `PATCH` | `/v2/<repository>/blobs/uploads/<uuid>` | Sube datos del blob |
| `PUT` | `/v2/<repository>/blobs/uploads/<uuid>?digest=<digest>` | Termina la subida de un blob |
| `HEAD` | `/v2/<repository>/manifests/<reference>` | Comprueba si existe un manifest |
| `GET` | `/v2/<repository>/manifests/<reference>` | Descarga un manifest |
| `PUT` | `/v2/<repository>/manifests/<reference>` | Sube un manifest y pone en cola un despliegue (`201`) |

No se puede listar repositorios (`/v2/_catalog`), listar tags ni borrar con la API del registry. Para listar o borrar imágenes usa `GET /api/service/images` y `DELETE /api/service/image`.
