<h1>Autenticación</h1>

Glue2 autentica cada petición una sola vez, antes de que llegue a ningún servicio. Admite tres tipos de credenciales: **claves API del proyecto**, **sesiones** y **credenciales de workload**. El resultado es una identidad firmada que verifican los servicios; nunca ven las credenciales en sí.

## Claves API del proyecto

Las claves API proporcionan autenticación máquina a máquina. Cada clave es una credencial de dos partes formada por un **Api-Key** (identificador público) y un **Api-Secret** (secreto privado). El secreto se guarda hasheado y no se puede recuperar después de crearlo.

Cada clave API pertenece exactamente a un proyecto y solo actúa sobre él. La misma clave funciona con todos los servicios de la plataforma:

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

El registry de Run acepta la misma clave como credenciales HTTP Basic (`docker login run.hola.cloud -u <api key> -p <api secret>`).

En la API de proyectos, una clave API solo puede leer su propio proyecto y sustituir sus routers; cualquier otra operación necesita una sesión (`403 ApiKeyNotAllowed`).

## Sesiones

La autenticación por sesión la usan los usuarios de la Consola de HolaCloud desde el navegador. Los usuarios inician sesión con Google o GitHub a través de `auth.hola.cloud`, y la sesión se guarda en una cookie HTTP-only y Secure para los subdominios de HolaCloud.

Un usuario puede ser owner de varios proyectos, así que una petición hecha con una sesión elige su proyecto con la cabecera `X-Project: <project-id>`. Glue2 comprueba que el usuario es miembro del proyecto; una petición con varias cabeceras `X-Project` se rechaza con `400`. Sin `X-Project` la petición no tiene proyecto, y los servicios que lo necesitan responden `403 project_required`.

## Credenciales de workload

El código que se ejecuta en HolaCloud (lambdas y contenedores de Run) recibe credenciales de corta duración de su propio proyecto y las envía como bearer token:

```http
Authorization: Bearer holawl1....
```

Son válidas durante 15 minutos por defecto, solo actúan sobre su propio proyecto y nunca se reenvían al backend. Una credencial inválida o caducada recibe `401`, y una credencial enviada de cualquier otra forma (sin el esquema `Bearer`, como contraseña, en `Api-Key`/`Api-Secret`) se rechaza con `401`. Consulta [Identidad de workloads](/es/docs/plataforma/identidad-de-workloads/).

## Autenticación opcional vs requerida

Glue2 resuelve la credencial y reenvía la petición; cada servicio decide qué necesita autenticación:

- Las peticiones anónimas pasan sin identidad. Los servicios responden `401 unauthenticated` en los endpoints que la necesitan.
- Las peticiones con una credencial inválida se rechazan con `401`.
- En los hosts de un proyecto, las claves API y las credenciales de workload solo se aceptan cuando las claves API están activadas en el proyecto.

## La identidad firmada

Después de autenticar, Glue2 elimina las cabeceras de identidad enviadas por el cliente y añade `X-Hola-Identity`: un token firmado con Ed25519, válido durante 60 segundos y solo para el host al que iba dirigida la petición, con el proyecto, el tipo de llamante (`user`, `apikey`, `workload`, `service`), el usuario y un id de petición. Los servicios lo verifican con las claves públicas de Glue2 y no confían en nada más. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

Los errores tienen la misma forma JSON en todos los servicios:

```json
{"error": {"code": "unauthenticated", "message": "...", "hint": "...", "docs_url": "..."}}
```

## Resumen del flujo de autenticación

```
Method        Credentials                    Typical Use            Scope
──────────────────────────────────────────────────────────────────────────────
API Key       Api-Key + Api-Secret           Scripts, CI, hola CLI  One project
Session       Cookie (http-only) + X-Project Browser users          The user's projects
Workload      Authorization: Bearer holawl1  Lambdas, containers    Their own project
```

## Gestión de claves API desde la Consola

Las claves API se gestionan en la Consola de HolaCloud, en **proyecto > API keys**. Desde allí puedes:

- Crear nuevos pares de claves (Api-Key + Api-Secret)
- Ver las claves existentes (el secreto se muestra una sola vez, al crearlo)
- Revocar claves

## Buenas prácticas de seguridad

- **Un proyecto por entorno**: staging y producción son proyectos distintos con claves distintas, así que una clave de staging nunca puede tocar producción.
- **Rota las claves con regularidad**: genera nuevos secretos y actualiza tus aplicaciones periódicamente.
- **Prefiere las credenciales de workload**: el código que se ejecuta en HolaCloud debería usar `hola.fetch` o `HOLA_TOKEN_URL` en lugar de claves API.
- **Solo HTTPS**: usa siempre `https://`; nunca envíes credenciales por HTTP plano.
- **Guarda los secretos de forma segura**: usa variables de entorno o un gestor de secretos. Nunca escribas secretos directamente en el código fuente.
- **Revoca de inmediato las claves comprometidas**: usa la Consola o la API para revocar las claves si se exponen.

## Siguientes pasos

- Aprende a crear y gestionar claves API en [Gestión de claves API](/es/docs/glue2/v1/gestionando-claves-api/).
- Revisa la arquitectura y el enrutamiento en [Arquitectura y Enrutamiento](/es/docs/glue2/v1/arquitectura-y-enrutamiento/).
