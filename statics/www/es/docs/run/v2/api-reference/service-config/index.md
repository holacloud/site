# Configuración del servicio

Guardar la configuración cambia la configuración **deseada** del servicio: el despliegue en ejecución mantiene la suya hasta que [despliegues](/es/docs/run/v1/api-reference/deploy/) o subas una imagen nueva.

## Guardar la configuración

```http
PUT /api/service/config
Host: run.hola.cloud
```

El cuerpo lleva el `repository` y la `config` completa. Los campos que omitas toman su valor por defecto, no el actual: lee antes el servicio (`GET /api/service`), cambia `desired_config` y envíalo de vuelta.

```bash
curl -X PUT "https://run.hola.cloud/api/service/config" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{
    "repository": "project-123/my-app",
    "config": {
      "internal_port": 8080,
      "cpus": 0.5,
      "memory_bytes": 536870912,
      "env": {"LOG_LEVEL": "debug"},
      "files": [{"path": "/etc/my-app/config.yaml", "content": "debug: true\n"}],
      "volumes": [{"name": "data", "path": "/data", "size_bytes": 1073741824}],
      "startup_timeout_seconds": 60,
      "stability_seconds": 3,
      "drain_seconds": 30
    }
  }'
```

| Campo | Por defecto | Descripción |
|-------|---------|-------------|
| `internal_port` | `8080` | Puerto en el que escucha el contenedor (`PORT` toma este valor) |
| `cpus` | `0.5` | Límite de CPU |
| `memory_bytes` | `536870912` | Límite de memoria (al menos 6 MiB) |
| `image_quota_bytes` | `0` | Cuota de almacenamiento de imágenes del repositorio (`0`: sin límite) |
| `env` | `{}` | Variables de entorno |
| `files` | `[]` | Archivos de configuración, montados en solo lectura: `path`, `content` (hasta 4 MiB) |
| `volumes` | `[]` | Volúmenes: `name`, `path`, `size_bytes`, `read_only` |
| `startup_timeout_seconds` | `60` | Tiempo que puede tardar el nuevo despliegue en aceptar TCP (1 a 3600) |
| `stability_seconds` | `3` | Tiempo que debe mantenerse sano antes de sustituir al anterior (0 a 300) |
| `drain_seconds` | `30` | Tiempo que se da al despliegue anterior para terminar sus peticiones (0 a 300) |

Los archivos y volúmenes reciben un `id` del servidor; consérvalo al reenviarlos y omítelo en los nuevos. Los campos desconocidos se rechazan con `400`. La respuesta es el servicio actualizado.

## Secretos

Los secretos son variables de entorno cuyos valores nunca se devuelven (el servicio solo muestra sus nombres en `secret_env`). Se inyectan al crear un contenedor, así que llegan al servicio en ejecución con el siguiente despliegue.

```bash
curl -X PUT "https://run.hola.cloud/api/service/secrets?repository=project-123/my-app" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"secret": {"DATABASE_URL": "postgres://user:password@db:5432/app"}}'
```

```bash
curl -X DELETE "https://run.hola.cloud/api/service/secrets?repository=project-123/my-app&key=DATABASE_URL" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Un secreto no puede llamarse como una variable de `env` (`409`). Las dos llamadas devuelven el servicio.
