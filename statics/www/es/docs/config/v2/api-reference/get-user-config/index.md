# Obtener preferencias de usuario

`GET /v1/config` devuelve el objeto de preferencias del usuario de la sesión, `{}` si todavía no se ha guardado nada. Es el mismo objeto en todos los proyectos.

## Autenticación

Una sesión de la consola (con o sin `X-Project`). Las API keys y las credenciales de workload reciben `403 user_required`. Consulta [Autenticación](/es/docs/config/v1/api-reference/).

## Petición

```bash
curl "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## Respuesta

```json
{
  "sidebar": {"collapsed": true},
  "theme": "dark"
}
```

## Errores

| Estado | Descripción |
|--------|-------------|
| 401 | `unauthenticated`: sin credencial válida |
| 403 | `user_required`: no es una sesión de usuario |
