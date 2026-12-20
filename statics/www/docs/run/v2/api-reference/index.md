# Run API Reference

Run is served at `https://run.hola.cloud`: the service API under `/api/*` (the one the console uses) and the Docker registry under `/v2/*`. A service is identified by its repository, `<project-id>/<app>`, passed as `repository` in the query string or in the JSON body.

## Authentication

Requests go through Glue, which accepts a project API key (`Api-Key` and `Api-Secret` headers), a console session with `X-Project: <project-id>`, or a workload credential, and forwards a signed identity to Run. See [Projects, API keys and identity](/docs/platform/identity/).

```bash
curl "https://run.hola.cloud/api/services" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

- Every call acts on the project of the identity: listings only show its services, and every `repository` named in the request must belong to it (otherwise `403`).
- Reads (`GET`) are allowed to any identity of the project; changes need the owner role.
- Without credentials `/api/*` answers `401`; an identity without a project gets `403 project_required`.
- The registry takes the same API key as user name and password: `docker login run.hola.cloud -u "$HOLA_API_KEY" -p "$HOLA_API_SECRET"`.

Authentication errors use the platform format `{"error": {"code", "message", "hint"}}`. Errors of the service API itself are `{"error": "<message>"}`: `400` invalid request, `404` service or deployment not found, `409` conflict (suspended service, no image yet, image in use).

## Services

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/services` | [List the services of the project](/docs/run/v1/api-reference/services/) |
| `GET` | `/api/service?repository=` | [Get a service](/docs/run/v1/api-reference/services/): configuration, deployments and events |
| `GET` | `/api/services/summary` | Compact state of every service |
| `GET` | `/api/service/summary?repository=` | Compact state of one service |
| `POST` | `/api/service/create` | [Create a service without pushing an image](/docs/run/v1/api-reference/services/) |
| `PUT` | `/api/service/config` | [Save the desired configuration](/docs/run/v1/api-reference/service-config/) |
| `PUT` | `/api/service/secrets?repository=` | [Set secrets](/docs/run/v1/api-reference/service-config/) |
| `DELETE` | `/api/service/secrets?repository=&key=` | [Remove a secret](/docs/run/v1/api-reference/service-config/) |
| `POST` | `/api/service/deploy` | [Deploy the desired configuration](/docs/run/v1/api-reference/deploy/) |
| `POST` | `/api/service/rollback` | [Roll back to a previous deployment](/docs/run/v1/api-reference/rollback-image/) |
| `POST` | `/api/service/stop` | [Suspend the service](/docs/run/v1/api-reference/stop-container/) |
| `POST` | `/api/service/resume` | [Reactivate a suspended service](/docs/run/v1/api-reference/stop-container/) |

## Images and volumes

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/service/images?repository=` | Images of the repository, with `usage_bytes` and `quota_bytes` |
| `DELETE` | `/api/service/image?repository=&digest=` | Delete an image (all its tags); `409` if a deployment uses it |
| `GET` | `/api/service/volume-backups?repository=&volume_id=` | List the backups of a volume |
| `PUT` | `/api/service/volume-backup-config` | Backup policy of a volume: `{"repository", "volume_id", "schedule", "keep"}`, `schedule` is `off`, `hourly`, `daily`, `weekly` or `monthly` |
| `POST` | `/api/service/volume-backup` | Back up a volume now: `{"repository", "volume_id"}` |
| `POST` | `/api/service/volume-restore` | Restore a backup: `{"repository", "volume_id", "backup_id"}` |

## Live updates and capabilities

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/service/stream?repository=` | Server-Sent Events: the full service on every change |
| `GET` | `/api/services/stream` | Server-Sent Events: the summaries of the project's services on every change |
| `GET` | `/api/capabilities` | Features of the node (volume quotas, log shipping, container security profile) |

## Registry

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/v2/` | [Docker Registry v2](/docs/run/v1/api-reference/docker-registry/) version check |
| `HEAD`, `GET` | `/v2/<repository>/manifests/<reference>` | Check or pull a manifest |
| `HEAD`, `GET` | `/v2/<repository>/blobs/<digest>` | Check or pull a blob |
| `POST`, `PATCH`, `PUT` | `/v2/<repository>/blobs/uploads/...` | Upload a blob |
| `PUT` | `/v2/<repository>/manifests/<reference>` | Push a manifest: a complete push deploys the service |

## Public

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/version` | [Version of Run](/docs/run/v1/api-reference/get-version/) |
| `GET` | `/openapi.json` | [OpenAPI specification](/docs/run/v1/api-reference/openapi/) |

Changing the project of a service (`/api/service/project`) is reserved to the platform operator.
