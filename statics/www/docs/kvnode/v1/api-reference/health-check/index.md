# Health checks

`GET /healthz`, `GET /livez`, `GET /startupz`, `GET /readyz`

Public probes: no credential is needed. They only report whether the node answers, without details about it.

## Example

```bash
curl "https://kvnode.hola.cloud/healthz"
```

Response `200 OK`:

```json
{"ok": true}
```

`/healthz`, `/livez` and `/startupz` answer `200` while the process is up. `/readyz` answers `503` with `{"ok": false}` while the node is not ready to serve (for example, a replica that is not in sync with its parent).
