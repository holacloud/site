# Getting Started

This guide deploys a container to Run, checks its state and puts it on a host of your project. You need a project and a project API key (console, **project > API keys**):

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

## 1. Write the application

Any image works as long as it listens on the internal port, 8080 by default (`PORT` is set to it):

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

## 2. Push the image

```bash
docker login run.hola.cloud -u "$HOLA_API_KEY" -p "$HOLA_API_SECRET"
docker build --push -t run.hola.cloud/project-123/my-app:latest .
```

Replace `project-123` with your project id. The push creates the service `project-123/my-app` and deploys it: the new version replaces the previous one only after it accepts TCP connections on the internal port and stays healthy for a few seconds.

## 3. Check the deployment

```bash
curl "https://run.hola.cloud/api/service?repository=project-123/my-app" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

The newest entry of `deployments` goes from `queued` and `starting` to `running` (or `failed`, with an `error`). The container output goes to the [project logs](/docs/platform/project-logs/) with `source: run`.

## 4. Change the configuration

Read `desired_config` from the previous response, change it and save it whole, then deploy it:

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

Fields left out of `config` take their defaults. See [Service configuration](/docs/run/v1/api-reference/service-config/) for every field, secrets included.

## 5. Serve it on a host

A host of the project reaches the service through a `container` router (`{"type": "container", "config": {"service": "my-app"}}`), configured in the console or with the Projects API. See [Routing and static sites](/docs/platform/routing/).

## Next steps

- [API reference](/docs/run/v1/api-reference/): rollback, stop, images and volume backups.
- [Workload identity](/docs/platform/workload-identity/): call other services from the container without API keys.
