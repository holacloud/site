# Estado del backend

Hace una petición a `https://<host>` con el primer host del primer router de cada proyecto, con un límite de 3 segundos, y devuelve lo que respondió cada uno.

## Autenticación

Solo administradores de la plataforma: la sesión de la consola de un usuario incluido en la configuración de administradores de Glue2. Las peticiones sin credenciales reciben `401`; las API keys y los usuarios que no son administradores reciben `403`.

## Petición

```http
GET /v0/status
Host: glue2.hola.cloud
```

```bash
curl "https://glue2.hola.cloud/v0/status" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## Respuesta

```json
[
  {
    "id": "project-123",
    "name": "My Project",
    "host": "my-project.hola.cloud",
    "status": 200,
    "statusText": "200 OK"
  },
  {
    "id": "project-456",
    "name": "Another Project",
    "host": "another-project.hola.cloud",
    "error": "Get \"https://another-project.hola.cloud\": context deadline exceeded (Client.Timeout exceeded while awaiting headers)"
  }
]
```

Cuando la petición falla, el elemento lleva `error` en lugar de `status` y `statusText`.
