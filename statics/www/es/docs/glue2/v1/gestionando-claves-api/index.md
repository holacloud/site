<h1>Gestión de claves API</h1>

Las claves API del proyecto son el método principal de autenticación máquina a máquina con los servicios de HolaCloud. Cada clave consta de un identificador público (Api-Key) y un secreto (Api-Secret). El secreto se guarda hasheado y no se puede recuperar después de crearlo. Cada clave pertenece exactamente a un proyecto y funciona con todos los servicios de la plataforma.

## Crear una clave API

### Desde la Consola

1. Inicia sesión en [https://console.hola.cloud](https://console.hola.cloud).
2. Abre el proyecto y ve a **API keys**.
3. Haz clic en **Create API Key**.
4. Copia el Api-Key y el Api-Secret inmediatamente: el secreto se muestra una sola vez.

### Con la API de proyectos

Las claves API se gestionan con la API de proyectos en `projects.hola.cloud`, con una sesión de la consola (las claves API no pueden gestionar claves API: `403 ApiKeyNotAllowed`). Los scopes deben nombrar exactamente un proyecto, uno del que seas owner:

```bash
curl -X POST "https://projects.hola.cloud/v0/apikeys" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "CI/CD Key",
    "scopes": [
      {
        "projects": ["project-123"],
        "host_rules": {"*": "{}"}
      }
    ]
  }'
```

Respuesta esperada:

```json
{
  "id": "apikey-...",
  "name": "CI/CD Key",
  "key": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "secret": "f0e1d2c3-b4a5-6789-0fed-cba987654321",
  "secret_id": "apisecret-...",
  "secrets": [...],
  "owner_id": "user-1234",
  "scopes": [{"projects": ["project-123"], "host_rules": {"*": "{}"}}],
  "create_timestamp": 1766224800000000000
}
```

| Error | Causa |
|---|---|
| `400 ProjectRequired` | Los scopes no nombran exactamente un proyecto |
| `403 Forbidden` | El proyecto no pertenece al usuario autenticado |

## Usar una clave API

Envía las cabeceras Api-Key y Api-Secret a cualquier host de la plataforma:

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

La CLI `hola` las lee de `HOLA_API_KEY` y `HOLA_API_SECRET`, o consigue una con `hola login`, que apruebas en el navegador. Se llama `hola CLI · <equipo>`.

## Listar claves API

```bash
curl "https://projects.hola.cloud/v0/apikeys" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

La respuesta es la lista de tus claves. Los secretos nunca se devuelven en los listados: solo se muestran una vez, al crearlos.

## Rotar un secreto

Una clave puede tener varios secretos, así que puedes rotarlos sin cortes de servicio:

```bash
# Step 1: Create a new secret for the key
curl -X POST "https://projects.hola.cloud/v0/apikeys/APIKEY_ID/secrets" \
  -H "Cookie: YOUR_SESSION_COOKIE"

# Step 2: Update your applications with the new Api-Secret

# Step 3: Delete the old secret
curl -X DELETE "https://projects.hola.cloud/v0/apikeys/APIKEY_ID/secrets/OLD_SECRET_ID" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

Un secreto que nunca se ha usado se puede borrar en cualquier momento. Un secreto usado solo se puede borrar cuando ya se ha usado un secreto más reciente, así que no puedes dejar fuera a una aplicación que todavía no se ha pasado al secreto nuevo.

## Revocar una clave API

```bash
curl -X DELETE "https://projects.hola.cloud/v0/apikeys/APIKEY_ID" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

Se borran la clave y todos sus secretos. Cualquier petición posterior que la use recibirá `401 Unauthorized`.

## Cómo validan los servicios las claves

Los servicios backend no validan las claves API. Lo hace Glue2, una vez por petición:

1. Glue2 lee las cabeceras `Api-Key` y `Api-Secret` (o las credenciales HTTP Basic en el caso del registry de Run).
2. Busca la clave y compara el secreto con el hash guardado.
3. Resuelve el proyecto de la clave.
4. Reenvía la petición con un `X-Hola-Identity` firmado (tipo `apikey`, el proyecto de la clave).
5. Si las credenciales no son válidas, devuelve `401 Unauthorized`.

El servicio verifica la identidad firmada y actúa sobre su proyecto. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

## Recomendaciones de seguridad

- **Trata el Api-Secret como una contraseña**: nunca lo escribas en logs, no lo subas al control de versiones ni lo compartas por canales inseguros.
- **Una clave por aplicación y entorno**: revocar una no rompe las demás.
- **Rota los secretos con regularidad**: crea un secreto nuevo, pasa tus aplicaciones a él y después borra el antiguo.
- **Revisa las claves con regularidad**: borra las claves que no se usan para reducir la superficie de ataque.
