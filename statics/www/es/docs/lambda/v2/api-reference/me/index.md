# Obtener la Identidad Actual

`GET /me` devuelve la identidad del llamante, tal como la verificó Glue.

## Ejemplo

```bash
curl "https://lambda.hola.cloud/me" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "X-Project: project-123"
```

## Respuesta

Para una sesión de usuario con `X-Project: project-123`:

```json
{
  "id": "user-123",
  "nick": "ana",
  "picture": "https://example.com/ana.png",
  "email": "ana@example.com",
  "kind": "user",
  "project_id": "project-123"
}
```

| Campo | Descripción |
|-------|-------------|
| `id` | El id del usuario; para una API key o un workload, su subject (`apikey:<id>`, `workload:lambda:<id>`) |
| `nick`, `picture`, `email` | El perfil del usuario; vacíos para API keys y workloads |
| `kind` | `user`, `apikey`, `workload` o `service` |
| `project_id` | El proyecto sobre el que actúa la petición (vacío para una sesión sin `X-Project`) |

## Errores

| Estado | Causa |
|--------|-------|
| 401 | Sin credenciales (cuerpo vacío) |
