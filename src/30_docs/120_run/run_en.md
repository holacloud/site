# Run

Run is HolaCloud's container service. Your service is a Docker repository of the project registry: a complete push of any tag deploys it to production. The previous version keeps serving until the new one accepts TCP connections on its internal port and stays healthy for the stability window; if it fails, the previous version stays.

## Getting Started

1. Authenticate with the registry, using a project API key:

```bash
docker login run.hola.cloud -u "$HOLA_API_KEY" -p "$HOLA_API_SECRET"
```

2. Build and push your image in one command:

```bash
docker build --push -t run.hola.cloud/<project-id>/my-app:latest .
```

The first segment of the repository is the project id: the push creates the service `<project-id>/my-app` in that project and deploys it. Glue validates the API key, and the registry only lets it push and pull `<project-id>/...`. The image and its layers are kept until you delete them in the console.

By default the container must listen on port 8080 (`PORT` is set to the internal port).

## Projects and Routing

- Services belong to the project of their repository. A project can have several services (`<project-id>/api`, `<project-id>/web`).
- The hosts of the project reach a service through a Glue `container` router (`{"type": "container", "paths": ["/svc"], "config": {"service": "my-app"}}`), so several services can share a host by path. See [Routing and static sites](/docs/platform/routing/).
- The container's stdout and stderr go to the [project logs](/docs/platform/project-logs/) with `source: run`.
- Every container receives `HOLA_PROJECT_ID`, `HOLA_DEPLOYMENT_ID`, `HOLA_SERVICE`, `HOLA_DOMAIN`, `HOLA_API_URL` and, when enabled, `HOLA_TOKEN_URL` and `HOLA_METADATA_SECRET` to get workload credentials and call the platform without API keys. See [Workload identity](/docs/platform/workload-identity/).

## Configuration

In the console, each service has:

- **Internal port** (8080 by default) and the **readiness probe**: before promotion, the candidate must accept TCP on the internal port and answer a valid HTTP request on `/`.
- **Resources**: CPU, memory, image quota; TCP wait, stability and drain times.
- **Environment variables**, **configuration files** (mounted read-only) and **volumes**.
- **Secrets**: environment variables whose values the API never returns (only their names); they are injected when the container is created.
- **Images**: kept indefinitely, deleted manually (images in use by a deployment cannot be deleted).

Each setting compares the **applied** value (active version) with the **desired** one; **Deploy changes** applies them, and so does the next push.

## How a container stops

On a new deployment the new version receives the traffic, the old one gets up to `drain_seconds` (30 by default) to finish its open requests, and then `SIGTERM`. It has **10 seconds** to close connections and save what it holds in memory before `SIGKILL`. Stopping the app or deleting its project sends `SIGTERM` at once; an emergency suspension kills it without waiting.

- Handle `SIGTERM`, and use the `exec` form in the Dockerfile (`CMD ["./app"]`): with `CMD ./app` a shell receives the signal and your app does not.
- What the app writes while it closes is in `hola logs`.
- During that time both versions may use the same volume.
- Ask for the credential of `HOLA_TOKEN_URL` before you need it to close: a stopping container cannot get a new one.

## WebSockets

They work without configuration. The platform does not close an idle connection, but send a ping every 30 seconds or so for the networks in between. On a new deployment, open connections last until the drain ends and the app stops: on `SIGTERM`, send the close frame. The client must always reconnect, with a growing wait. `X-Hola-Identity` is only checked when connecting: closing the session does not close the WebSocket.

## The address of the client

Read it from `X-Real-Ip`, which Glue sets. The first value of `X-Forwarded-For` is chosen by the client.

## Operations

- **History**: each deployment keeps its digest and a copy of its configuration, so a **rollback** restores both (never the data of the volumes).
- **Emergency**: **Suspend now** removes the routes, stops the containers and blocks pushes until **Reactivate**.
- The state of the deployment is shown in the console: accepted is not the same as available.

The [hola CLI](/docs/cli/) builds, uploads, configures and routes the containers declared in `hola.yaml`, with secrets stored by `hola secrets set`.
