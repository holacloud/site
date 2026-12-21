<h1>Lambda</h1>

HolaCloud Lambda permite publicar pequeños manejadores HTTP que se ejecutan dentro de HolaCloud. Una lambda pertenece a un proyecto y almacena su código fuente y su ruta (`method` y `path`). Los hosts del proyecto la sirven mediante routers `lambda`, y se gestiona con la API de Lambda en `lambda.hola.cloud`.

## Funciones Principales

### Lenguajes Soportados
Lambda acepta estos valores de `language`: `javascript`, `static-html`, `static-css` y `static-js`. Cualquier otro valor se guarda como `javascript`. Los lenguajes estáticos sirven `code` tal cual, con el `Content-Type` `text/html`, `text/css` o `text/javascript`.

### Enrutamiento HTTP
Cada lambda tiene un `method` (como `GET`, o `*` para cualquier método) y un `path` (como `/api/items/{id}`). Un [router `lambda`](/es/docs/plataforma/enrutado/) en un host del proyecto envía las peticiones a las lambdas del proyecto, y responde la lambda cuyo método y ruta coinciden con la petición. Consulta [Invocando Funciones Lambda](/es/docs/lambda/v1/invocando-funciones/).

### Endpoints Públicos
Las rutas de un proyecto son públicas: cualquiera puede llamar a `https://<tu host>/api/items/42`. La lambda sabe quién llama con `auth()` (la identidad verificada por Glue, o `null`) y decide qué permite.

### API de Gestión
Usa la API de Lambda autenticada (`https://lambda.hola.cloud/api/v0/...`) para crear, consultar, actualizar, borrar y probar lambdas. Consulta la [referencia de la API](/es/docs/lambda/v1/api-reference/).

## Casos de Uso

- **APIs HTTP**: pequeños manejadores de peticiones apoyados en servicios de HolaCloud (InceptionDB, Files...).
- **Webhooks**: recibe eventos de terceros en una ruta del host de tu proyecto, como `POST /webhooks/github`.
- **Respuestas Estáticas**: sirve HTML, CSS o JavaScript de cliente con los lenguajes estáticos.
- **Webs con backend**: un router `static` para la web y un router `lambda` para `/api` en el mismo host.

## Campos de Lambda

Los registros Lambda usan estos campos: `id`, `created_timestamp`, `owner`, `project_id`, `name`, `language`, `code`, `method` y `path`.

## Proyectos y permisos

Una lambda pertenece al proyecto de la identidad que la creó (`project_id`). Cualquier identidad del proyecto (la sesión de un miembro o una API key del proyecto) puede leerla y ejecutarla; crear, modificar y borrar lambdas requiere el rol owner (hoy todos los miembros son owners). Las lambdas creadas antes de los proyectos solo están disponibles para su `owner`, con una sesión de usuario. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

## Runtime

Una lambda JavaScript es un script que lee la petición y escribe la respuesta con funciones del runtime:

```javascript
var input = JSON.parse(body() || "{}");          // request body
var id = param("id");                             // path parameter {id}
var who = auth();                                 // verified caller, or null
console.log("request " + requestId());            // goes to the project logs
setHeader("Content-Type", "application/json");
writeStatus(201);
write(JSON.stringify({ ok: true, id: id, user: who && who.user && who.user.id }));
```

- `auth()` devuelve la identidad verificada por Glue (`user`, `kind`, `subject`, `project`, `roles`, `request_id`...) o `null`.
- `console.log/info/warn/error/debug`, las excepciones no capturadas, los timeouts y los errores de compilación van a los [logs del proyecto](/es/docs/plataforma/logs-del-proyecto/) con `source: lambda`.
- `hola.fetch(service, path, options)` llama a los servicios de la plataforma (InceptionDB, Files...) como el proyecto de la lambda, sin API keys; `hola.url(service)` y `hola.token()` dan la URL y la credencial. Consulta [Identidad de workloads](/es/docs/plataforma/identidad-de-workloads/).

La lista completa de funciones y límites está en la referencia del [runtime JavaScript](/es/docs/lambda/v1/runtime/).

Para desplegar lambdas junto con una web estática, bases de datos y rutas, usa la [CLI hola](/es/docs/cli/).
