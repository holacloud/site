<h1>Lambda</h1>

HolaCloud Lambda lets you publish small HTTP handlers that run inside HolaCloud. A lambda belongs to a project and stores its source code and route metadata. The project's hosts serve it through `lambda` routers, and it can be managed through the Lambda API at `lambda.hola.cloud`.

## Key Features

### Supported Languages
Lambda accepts these `language` values: `javascript`, `static-html`, `static-css`, and `static-js`.

### HTTP Routing
Each lambda can store a `method` and `path`. Use these fields to describe how the lambda should be reached through the mux router or your application routing layer.

### Public and Admin Invocation
Use authenticated admin endpoints to create, inspect, update, delete, and run lambdas. Use public run and mux endpoints when a lambda must be callable by webhooks, browsers, or other external clients.

## Use Cases

- **HTTP APIs**: Build small request handlers backed by HolaCloud services.
- **Webhooks**: Receive third-party events through a public `/run/{lambda_id}` URL.
- **Static Responses**: Serve HTML, CSS, or client-side JavaScript snippets with the static language modes.
- **Mux Routing**: Route owner-scoped paths through `/mux/{owner_id}/*`.

## Lambda Fields

Lambda records use these fields: `id`, `created_timestamp`, `owner`, `project_id`, `name`, `language`, `code`, `method`, and `path`.

## Projects and Permissions

A lambda belongs to the project of the identity that created it (`project_id`). Any identity of the project (a member's session or a project API key) can read and run it; creating, modifying and deleting lambdas needs the owner role (today every member is an owner). Lambdas created before projects are only available to their `owner`, with a user session. See [Projects, API keys and identity](/docs/platform/identity/).

## Runtime

A JavaScript lambda reads the request and writes the response with functions of the runtime:

```javascript
var input = JSON.parse(body() || "{}");          // request body
var id = param("id");                             // path parameter {id}
var who = auth();                                 // verified caller, or null
console.log("request " + requestId());            // goes to the project logs
setHeader("Content-Type", "application/json");
writeStatus(201);
write(JSON.stringify({ ok: true, id: id, user: who && who.user && who.user.id }));
```

- `auth()` returns the identity verified by Glue (`user`, `kind`, `subject`, `project`, `roles`, `request_id`...) or `null`.
- `console.log/info/warn/error/debug`, uncaught exceptions, timeouts and compilation errors go to the [project logs](/docs/platform/project-logs/) with `source: lambda`.
- `hola.fetch(service, path, options)` calls the platform services (InceptionDB, Files...) as the lambda's project, without API keys; `hola.url(service)` and `hola.token()` give the URL and the credential. See [Workload identity](/docs/platform/workload-identity/).

To deploy lambdas together with a static website, databases and routes, use the [hola CLI](/docs/cli/).

