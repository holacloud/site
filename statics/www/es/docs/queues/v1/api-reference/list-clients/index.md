# Listar Clientes

`GET /v1/clients` devuelve los lectores y escritores del proyecto del llamante que están conectados ahora, indexados por id de conexión. Un cliente existe mientras su petición `:read` o `:write` está abierta.

```bash
curl "https://queues.hola.cloud/v1/clients" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

```json
{
  "0d8f3c1e-5b2a-4c7d-9e6f-1a2b3c4d5e6f": {
    "id": "0d8f3c1e-5b2a-4c7d-9e6f-1a2b3c4d5e6f",
    "queue": "jobs",
    "start": "2026-12-20T10:00:00Z",
    "IP": "10.0.0.5:51234",
    "reads": 12,
    "writes": 0
  }
}
```

| Campo | Descripción |
|-------|-------------|
| `queue` | La cola de la que lee o en la que escribe |
| `start` | Cuándo empezó la petición |
| `IP` | Dirección remota de la conexión, tal como la ve el servicio |
| `reads`, `writes` | Mensajes leídos o escritos por esta petición hasta ahora |
