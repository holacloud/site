# Actualizar preferencias de usuario

`PATCH /v1/config` fusiona un objeto JSON con las preferencias del usuario de la sesión (JSON merge patch): las claves que envías sustituyen sus valores, las demás se conservan, y `null` borra una clave.

## Autenticación

Una sesión de la consola (con o sin `X-Project`). Las API keys y las credenciales de workload reciben `403 user_required`. Consulta [Autenticación](/es/docs/config/v1/api-reference/).

## Petición

```bash
curl -X PATCH "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"theme": "dark", "sidebar": {"collapsed": true}}'
```

## Respuesta

`200` con el cuerpo vacío. Para borrar una clave, envíala como `null`:

```bash
curl -X PATCH "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"sidebar": null}'
```

## Errores

| Estado | Descripción |
|--------|-------------|
| 400 | Cuerpo JSON mal formado |
| 401 | `unauthenticated`: sin credencial válida |
| 403 | `user_required`: no es una sesión de usuario |
