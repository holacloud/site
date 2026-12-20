# Primeros pasos

Esta guía despliega un contenedor en Run, comprueba su estado y lo pone en un host de tu proyecto. Necesitas un proyecto y una API key del proyecto (consola, **proyecto > API keys**):

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

## 1. Escribe la aplicación

Sirve cualquier imagen que escuche en el puerto interno, 8080 por defecto (`PORT` toma ese valor):

```go
package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

```dockerfile
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /hello .

FROM scratch
COPY --from=build /hello /hello
ENTRYPOINT ["/hello"]
```

## 2. Sube la imagen

```bash
docker login run.hola.cloud -u "$HOLA_API_KEY" -p "$HOLA_API_SECRET"
docker build --push -t run.hola.cloud/project-123/my-app:latest .
```

Sustituye `project-123` por el id de tu proyecto. El push crea el servicio `project-123/my-app` y lo despliega: la nueva versión sustituye a la anterior solo cuando acepta conexiones TCP en el puerto interno y se mantiene sana unos segundos.

## 3. Comprueba el despliegue

```bash
curl "https://run.hola.cloud/api/service?repository=project-123/my-app" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

La entrada más reciente de `deployments` pasa de `queued` y `starting` a `running` (o a `failed`, con un `error`). La salida del contenedor va a los [logs del proyecto](/es/docs/plataforma/logs-del-proyecto/) con `source: run`.

## 4. Cambia la configuración

Lee `desired_config` de la respuesta anterior, cámbiala y guárdala completa; después despliégala:

```bash
curl -X PUT "https://run.hola.cloud/api/service/config" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"repository": "project-123/my-app", "config": {"internal_port": 8080, "env": {"LOG_LEVEL": "debug"}}}'

curl -X POST "https://run.hola.cloud/api/service/deploy" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"repository": "project-123/my-app"}'
```

Los campos que no aparecen en `config` toman su valor por defecto. Consulta [Configuración del servicio](/es/docs/run/v1/api-reference/service-config/) para ver todos los campos, secretos incluidos.

## 5. Sírvelo en un host

Un host del proyecto llega al servicio a través de un router `container` (`{"type": "container", "config": {"service": "my-app"}}`), que se configura en la consola o con la API de Projects. Consulta [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/).

## Siguientes pasos

- [Referencia de API](/es/docs/run/v1/api-reference/): rollback, parada, imágenes y copias de seguridad de volúmenes.
- [Identidad de workloads](/es/docs/plataforma/identidad-de-workloads/): llama a otros servicios desde el contenedor sin API keys.
