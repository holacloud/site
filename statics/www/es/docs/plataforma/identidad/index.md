# Proyectos, API keys e identidad

Glue autentica cada petición una sola vez, con una sesión, una API key del proyecto o una credencial de workload, y resuelve el **proyecto** sobre el que actúa la petición. Los servicios reciben ese resultado como una identidad firmada y nunca ven tus credenciales.

```
client ──(cookie | Api-Key/Api-Secret | Bearer holawl1...)──▶ Glue ──(X-Hola-Identity)──▶ service
```

## API keys del proyecto

Una API key del proyecto es un par: un `Api-Key` público y un `Api-Secret` privado. Pertenece exactamente a un proyecto y solo actúa sobre él.

Crea una en la consola (**proyecto > API keys**). El secreto se muestra una sola vez: guárdalo en un gestor de secretos o en variables de entorno, nunca en tu código.

Envía las dos cabeceras a cualquier host de la plataforma. La misma key funciona con todos los servicios:

```bash
curl "https://inceptiondb.hola.cloud/v1/databases" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

El registry de Docker de Run acepta la misma key como usuario y contraseña:

```bash
docker login run.hola.cloud -u "$HOLA_API_KEY" -p "$HOLA_API_SECRET"
```

Las API keys también se pueden gestionar con la API de proyectos, con una sesión de la consola. Una key debe nombrar exactamente un proyecto en sus scopes (si no, `400 ProjectRequired`):

```bash
curl -X POST "https://projects.hola.cloud/v0/apikeys" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"name": "ci", "scopes": [{"projects": ["project-123"], "host_rules": {"*": "{}"}}]}'
```

La respuesta contiene la `key` y el `secret`. Consulta [Gestión de claves API](/es/docs/glue2/v1/gestionando-claves-api/) para listar, rotar y borrar keys.

Una API key puede leer el proyecto y sustituir sus routers en la API de proyectos (consulta [Enrutado](/es/docs/plataforma/enrutado/)). Todo lo demás allí (crear o borrar proyectos, owners, API keys, validaciones de hosts) necesita una sesión: las API keys reciben `403 ApiKeyNotAllowed`.

## Sesiones

Las personas usan la consola con una sesión del navegador (login con Google o GitHub). Una sesión pertenece a un usuario, que puede ser owner de varios proyectos, así que las peticiones hechas con una sesión eligen el proyecto con la cabecera `X-Project: <project-id>`. Glue comprueba que el usuario es miembro de ese proyecto antes de usarlo; una petición con varias cabeceras `X-Project` se rechaza con `400`.

## Credenciales de workload

El código que se ejecuta en HolaCloud (lambdas y contenedores) no necesita API keys: la plataforma le da una credencial de corta duración de su propio proyecto. Consulta [Identidad de workloads](/es/docs/plataforma/identidad-de-workloads/).

## La identidad firmada

Glue reenvía cada petición autenticada con una cabecera `X-Hola-Identity`: un token firmado por Glue con Ed25519 (`hola1.<payload>.<signature>`). Indica:

- el **proyecto** sobre el que actúa la petición (el owner de cada recurso que crea o lee);
- el **tipo** de llamante: `user`, `apikey`, `workload` o `service`;
- el usuario que hay detrás de la llamada (el usuario de la sesión, o el creador de la API key) y sus roles;
- un **id de petición**, también en la cabecera `X-Request-Id`, para correlacionar los logs.

Los tokens duran 60 segundos y se firman para el host al que iba dirigida la petición, así que un token recibido por un servicio no se puede reutilizar contra otro. Las claves públicas de Glue se publican en `https://glue2.hola.cloud/.well-known/hola-identity-keys`.

Los servicios solo confían en esta cabecera. Las cabeceras de identidad que envían los clientes, como `X-Glue-Authentication`, `X-Holacloud-Project-Id` o `X-Holacloud-Tenant-Project-Id`, no son de confianza, y `X-Project` solo la lee Glue.

Tu propio código también recibe la identidad verificada:

- En una lambda, `auth()` devuelve el llamante (`user.{id,nick,email,picture}`, `kind`, `subject`, `project`, `route_project`, `roles`, `request_id`, `api_key`) o `null` en las peticiones anónimas. El token firmado en sí no es visible para la lambda.
- Un contenedor recibe la cabecera `X-Hola-Identity` tal como la envió Glue. Consulta [cómo verificarla](/es/docs/plataforma/verificar-identidad/).

## A quién pertenece cada cosa

| Servicio | Qué pertenece al proyecto |
|---|---|
| InceptionDB | Bases de datos |
| Lambda | Lambdas |
| Files | Buckets (los ficheros pertenecen al proyecto de su bucket) |
| InstantLogs | Loggers, incluido el [logger del proyecto](/es/docs/plataforma/logs-del-proyecto/) |
| Run | Servicios de contenedores: el repositorio `<project-id>/<app>` del registry |
| Config | Configuraciones `v0` (`v1` guarda las preferencias de cada usuario) |
| Scheduler | Schedulers: cada proyecto tiene su propio espacio de nombres |
| Queues | Colas: cada proyecto tiene su propio espacio de nombres, así que dos proyectos pueden tener cada uno una cola `jobs` |
| KVNode | Colecciones: cada proyecto tiene su propio espacio de nombres |

Las reglas son las mismas en todas partes:

- Cualquier identidad del proyecto (la sesión de un miembro o una API key del proyecto) puede leer los recursos del proyecto. Crearlos, modificarlos y borrarlos requiere el rol **owner**; hoy todos los miembros y todas las API keys del proyecto son owners.
- Los recursos de otros proyectos responden `404` (o `403`), nunca su contenido.
- Las llamadas sin proyecto reciben `403 project_required`.

### Recursos creados antes de los proyectos

Los recursos creados antes de que existieran los proyectos no tienen proyecto. Siguen disponibles para los usuarios que son sus owners, con una sesión y sin `X-Project`, pero nunca para las API keys. Crear recursos sin proyecto está obsoleto y solo se permite a las sesiones de usuario.
