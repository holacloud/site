# Enrutado y webs estáticas

Cada proyecto tiene **hosts** (su subdominio gratuito y tus propios dominios verificados) y **routers**, que deciden qué sirve cada petición a esos hosts: las lambdas del proyecto, una web estática desde un bucket, un contenedor u otro servidor HTTP.

## Routers

Un router tiene un `type`, los `hosts` que sirve, `paths` opcionales y una `config`. Varios routers pueden compartir un host sirviendo rutas distintas:

```json
{"routers": [
  {"type": "static",    "hosts": [{"name": "app.example.com"}], "paths": ["/"],
   "config": {"bucket": "bucket-...", "root": "", "index": "index.html", "spa": true}},
  {"type": "lambda",    "hosts": [{"name": "app.example.com"}], "paths": ["/api", "/whoami"], "config": {}},
  {"type": "container", "hosts": [{"name": "app.example.com"}], "paths": ["/svc"], "config": {"service": "api"}},
  {"type": "proxy",     "hosts": [{"name": "other.example.com"}], "config": {"destination": "https://upstream.example"}}
]}
```

| Tipo | Sirve |
|---|---|
| `lambda` | Las lambdas del proyecto, por su método y su ruta. Es el tipo por defecto. |
| `static` | Una web desde un bucket del proyecto, ver más abajo. |
| `container` | Un servicio de Run del proyecto, ver más abajo. |
| `proxy` | Otro servidor HTTP, `config.destination`. |

## Rutas

`paths` son prefijos de ruta; sin `paths` equivale a `["/"]`.

- En cada host **gana el prefijo más largo que coincide**, por segmentos: `/api` (o `/api/`) coincide con `/api`, `/api/` y `/api/x`, nunca con `/apix`.
- La ruta **no se reescribe**: las lambdas y los contenedores ven la ruta completa (`/api/x`, no `/x`).
- Una petición que no coincide con ningún prefijo recibe `404 {"error":{"code":"not_found",...}}`.
- Cuando el login del proyecto está activado (`auth.enabled`), `/auth*` es el login del proyecto, antes del enrutado por rutas.
- Un host con un único router en `/` funciona exactamente igual que antes de que existieran las rutas.

Reglas que se comprueban al guardar los routers: las rutas empiezan por `/`, como mucho 20 por router y 200 caracteres cada una, sin `..`, espacios, `?`, `#`, `%` ni `\`; un par (host, ruta) lo sirve un solo router (`400 DuplicatedRoute`; `/api` y `/api/` son la misma ruta); los hosts deben pertenecer al proyecto (`400 UnknownHost`).

## Webs estáticas desde un bucket

Un router `static` publica los ficheros de un bucket como una web.

| `config` | |
|---|---|
| `bucket` | Obligatorio: un id de bucket del proyecto |
| `root` | Prefijo opcional dentro del bucket, como `dist` |
| `index` | Documento índice, `index.html` por defecto |
| `spa` | `true` para aplicaciones de una sola página; `false` por defecto |

- Solo `GET` y `HEAD` (los demás métodos reciben `405`).
- El fichero es `root` + la ruta de la petición; las rutas que terminan en `/` reciben el índice. Las rutas con segmentos `.` o `..` son `404`.
- Con `spa: true`, una ruta que no se encuentra y cuyo último segmento no tiene `.` sirve el índice de la raíz, así que las rutas del lado del cliente funcionan. Si no, `404`.
- Las respuestas llevan `Content-Type` (según la extensión del fichero), `ETag` y `Last-Modified`, y responden a `If-None-Match`/`If-Modified-Since` con `304` y a las peticiones `Range` con `206`. Los ficheros HTML y el índice llevan `Cache-Control: no-cache`; los demás ficheros, `public, max-age=60`.
- Los ficheros de texto de 1 KiB a 8 MiB (HTML, CSS, JavaScript, JSON, SVG, wasm...) se envían con gzip a los clientes que lo aceptan. `Cache-Control: no-transform` en las cabeceras del router lo desactiva. Las respuestas de lambdas y contenedores no se comprimen.
- Glue lee el bucket con una identidad de solo lectura del proyecto: la web nunca puede modificar ficheros. Un bucket de otro proyecto responde `404`.

Subir un fichero con el mismo nombre lo sustituye, así que publicar una nueva versión de la web es volver a subir sus ficheros. La [CLI hola](/es/docs/cli/) lo hace por ti y solo sube los ficheros que han cambiado.

Los ficheros servidos directamente por el servicio Files (`files.hola.cloud`) están aislados (`Content-Security-Policy: sandbox`): una página HTML subida no puede ejecutar scripts ahí. Publica las webs con un router `static` en tu propio host.

### Cabeceras de respuesta

`HeadersOut` añade cabeceras a todas las respuestas del router, también a los errores. En `hola.yaml` es [`static.headers`](/es/docs/cli/manifiesto/).

```json
{"type": "static", "hosts": [{"name": "app.example.com"}], "paths": ["/"], "config": {"bucket": "bucket-123"},
 "HeadersOut": {"Content-Security-Policy": "default-src 'self'; frame-ancestors 'none'", "X-Frame-Options": "DENY"}}
```

Hasta 32 cabeceras y 8 KiB por router. Las del transporte, las cookies o la plataforma se rechazan con `400 ReservedHeader`: `Set-Cookie`, `Content-Length`, `Content-Encoding`, `ETag`, `Connection`, `X-Hola-*`...

## Contenedores

Un router `container` envía las peticiones a un servicio de Run del proyecto. `config.service` es el nombre del servicio, como `api` para el repositorio `<project-id>/api`.

Glue siempre le dice a Run para qué proyecto es la petición (el proyecto del router, nunca un valor enviado por el cliente), así que un router nunca puede llegar al contenedor de otro proyecto. Glue también pone `X-Holacloud-Service: <service>`, sustituyendo cualquier valor enviado por el cliente.

| Estado | Código | Causa |
|---|---|---|
| 400 | `invalid_service` | El nombre del servicio no es un nombre de repositorio válido |
| 502 | `service_not_found` | El proyecto no tiene ese servicio |
| 503 | `service_unavailable` | El servicio está suspendido o no tiene ningún despliegue en marcha |

Las sesiones, las API keys y las credenciales de workload se resuelven en los routers de contenedores igual que en cualquier otro router, y el contenedor recibe la identidad firmada en `X-Hola-Identity`.

## Gestionar los routers con una API key

La API de proyectos acepta la propia API key del proyecto para dos operaciones, de modo que el CI y la [CLI hola](/es/docs/cli/) pueden desplegar sin una sesión del navegador:

| Endpoint | |
|---|---|
| `GET /v0/projects/{project_id}` | El proyecto, con sus hosts y sus routers |
| `PATCH /v0/projects/{project_id}/routers` | Sustituye todos los routers: `{"routers": [...]}` |

```bash
curl -X PATCH "https://projects.hola.cloud/v0/projects/project-123/routers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"routers": [{"type": "static", "hosts": [{"name": "app.example.com"}], "paths": ["/"], "config": {"bucket": "bucket-123", "index": "index.html", "spa": true}}]}'
```

- El `PATCH` es una sustitución completa: envía todos los routers, también los que no cambian.
- Con una API key, los routers solo pueden usar hosts ya verificados para el proyecto (`400 UnverifiedHost` o `UnknownHost`). Añadir un dominio sigue necesitando una sesión: añádelo en la consola y verifícalo con un registro DNS `TXT` con el token de validación, o con un `CNAME` a `hola.cloud`.
- Una key de otro proyecto recibe `403`. Todos los demás endpoints de la API de proyectos responden `403 ApiKeyNotAllowed` a las API keys, y las credenciales de workload se rechazan (`403`).
