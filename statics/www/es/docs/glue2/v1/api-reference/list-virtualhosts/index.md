# Listar hosts virtuales

Devuelve los hosts que enruta ahora la puerta de enlace: los hosts de todos los proyectos (subdominios y dominios propios verificados).

## Autenticación

Solo administradores de la plataforma: la sesión de la consola de un usuario incluido en la configuración de administradores de Glue2. Las peticiones sin credenciales reciben `401`; las API keys y los usuarios que no son administradores reciben `403`.

## Petición

```http
GET /v0/virtualhosts
Host: glue2.hola.cloud
```

```bash
curl "https://glue2.hola.cloud/v0/virtualhosts" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## Respuesta

```json
["my-project.hola.cloud", "www.example.com"]
```
