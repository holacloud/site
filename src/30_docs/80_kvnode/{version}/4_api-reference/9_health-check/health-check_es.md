# Comprobaciones de salud

`GET /healthz`, `GET /livez`, `GET /startupz`, `GET /readyz`

Sondas públicas: no hace falta ninguna credencial. Solo indican si el nodo responde, sin detalles sobre él.

## Ejemplo

```bash
curl "https://kvnode.hola.cloud/healthz"
```

Respuesta `200 OK`:

```json
{"ok": true}
```

`/healthz`, `/livez` y `/startupz` responden `200` mientras el proceso está en marcha. `/readyz` responde `503` con `{"ok": false}` mientras el nodo no está listo para servir (por ejemplo, una réplica que no está sincronizada con su padre).
