<h1>Lambda</h1>

HolaCloud Lambda permite publicar pequeños manejadores HTTP que se ejecutan dentro de HolaCloud. Una lambda pertenece a un proyecto y almacena su código fuente y sus metadatos de ruta. Los hosts del proyecto la sirven mediante routers `lambda`, y se puede gestionar con la API de Lambda en `lambda.hola.cloud`.

## Funciones Principales

### Lenguajes Soportados
Lambda acepta estos valores de `language`: `javascript`, `static-html`, `static-css` y `static-js`.

### Enrutamiento HTTP
Cada lambda puede almacenar `method` y `path`. Usa estos campos para describir cómo debe alcanzarse la lambda mediante el mux router o la capa de rutas de tu aplicación.

### Invocación Pública y Administrativa
Usa endpoints administrativos autenticados para crear, inspeccionar, actualizar, eliminar y ejecutar lambdas. Usa los endpoints públicos de ejecución y mux cuando una lambda deba ser llamada por webhooks, navegadores u otros clientes externos.

## Casos de Uso

- **APIs HTTP**: Crea pequeños manejadores de solicitudes apoyados en servicios de HolaCloud.
- **Webhooks**: Recibe eventos de terceros mediante una URL pública `/run/{lambda_id}`.
- **Respuestas Estáticas**: Sirve fragmentos HTML, CSS o JavaScript de cliente con los modos estáticos.
- **Rutas Mux**: Enruta paths por propietario mediante `/mux/{owner_id}/*`.

## Campos de Lambda

Los registros Lambda usan estos campos: `id`, `created_timestamp`, `owner`, `project_id`, `name`, `language`, `code`, `method` y `path`.

## Proyectos y permisos

Una lambda pertenece al proyecto de la identidad que la creó (`project_id`). Cualquier identidad del proyecto (la sesión de un miembro o una API key del proyecto) puede leerla y ejecutarla; crear, modificar y borrar lambdas requiere el rol owner (hoy todos los miembros son owners). Las lambdas creadas antes de los proyectos solo están disponibles para su `owner`, con una sesión de usuario. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

## Runtime

Una lambda JavaScript lee la petición y escribe la respuesta con funciones del runtime:

```javascript
var input = JSON.parse(body() || "{}");          // cuerpo de la petición
var id = param("id");                             // parámetro de ruta {id}
var who = auth();                                 // llamante verificado, o null
console.log("request " + requestId());            // va a los logs del proyecto
setHeader("Content-Type", "application/json");
writeStatus(201);
write(JSON.stringify({ ok: true, id: id, user: who && who.user && who.user.id }));
```

- `auth()` devuelve la identidad verificada por Glue (`user`, `kind`, `subject`, `project`, `roles`, `request_id`...) o `null`.
- `console.log/info/warn/error/debug`, las excepciones no capturadas, los timeouts y los errores de compilación van a los [logs del proyecto](/es/docs/plataforma/logs-del-proyecto/) con `source: lambda`.
- `hola.fetch(service, path, options)` llama a los servicios de la plataforma (InceptionDB, Files...) como el proyecto de la lambda, sin API keys; `hola.url(service)` y `hola.token()` dan la URL y la credencial. Consulta [Identidad de workloads](/es/docs/plataforma/identidad-de-workloads/).

Para desplegar lambdas junto con una web estática, bases de datos y rutas, usa la [CLI hola](/es/docs/cli/).
