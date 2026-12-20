# Docker Registry

Run includes the Docker Registry v2 endpoints that `docker push` and `docker pull` use, at `run.hola.cloud`. Your service is a repository `<project-id>/<app>`, and a complete push of any tag deploys it.

## Login

Use a project API key as user name and password:

```bash
docker login run.hola.cloud -u "$HOLA_API_KEY" -p "$HOLA_API_SECRET"
```

Glue validates the key and forwards the identity of its project to Run. That identity can only push and pull repositories that start with its project id: other repositories answer `403` (`DENIED`). Pushing needs the owner role.

## Push and pull

```bash
docker build --push -t run.hola.cloud/project-123/my-app:latest .
docker pull run.hola.cloud/project-123/my-app:latest
```

The first push creates the service `project-123/my-app` in the project. Every image is kept until you delete it (console, or `DELETE /api/service/image`); the image quota of the service (`image_quota_bytes`) limits the space they use. Pushing to a suspended service is refused.

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/v2/` | API version check (`Docker-Distribution-API-Version: registry/2.0`) |
| `HEAD` | `/v2/<repository>/blobs/<digest>` | Check whether a blob exists |
| `GET` | `/v2/<repository>/blobs/<digest>` | Download a blob |
| `POST` | `/v2/<repository>/blobs/uploads/` | Start a blob upload |
| `PATCH` | `/v2/<repository>/blobs/uploads/<uuid>` | Upload blob data |
| `PUT` | `/v2/<repository>/blobs/uploads/<uuid>?digest=<digest>` | Finish a blob upload |
| `HEAD` | `/v2/<repository>/manifests/<reference>` | Check whether a manifest exists |
| `GET` | `/v2/<repository>/manifests/<reference>` | Download a manifest |
| `PUT` | `/v2/<repository>/manifests/<reference>` | Push a manifest and queue a deployment (`201`) |

Listing repositories (`/v2/_catalog`), listing tags and deleting through the registry API are not supported. To list or delete images use `GET /api/service/images` and `DELETE /api/service/image`.
