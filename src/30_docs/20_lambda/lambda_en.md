<h1>Lambda</h1>

HolaCloud Lambda lets you publish small HTTP handlers that run inside HolaCloud. A lambda belongs to a project and stores its source code and its route (`method` and `path`). The project's hosts serve it through `lambda` routers, and it is managed with the Lambda API at `lambda.hola.cloud`.

## Key Features

### Supported Languages
Lambda accepts these `language` values: `javascript`, `static-html`, `static-css`, and `static-js`. Any other value is stored as `javascript`. The static languages serve `code` as is, with the `Content-Type` `text/html`, `text/css` or `text/javascript`.

### HTTP Routing
Each lambda has a `method` (such as `GET`, or `*` for any method) and a `path` (such as `/api/items/{id}`). A [`lambda` router](/docs/platform/routing/) on a host of the project sends the requests to the project's lambdas, and the lambda whose method and path match the request answers it. See [Invoking Lambda Functions](/docs/lambda/v1/invoking-functions/).

### Public Endpoints
The routes of a project are public: anyone can call `https://<your host>/api/items/42`. The lambda knows who is calling with `auth()` (the identity verified by Glue, or `null`) and decides what to allow.

### Management API
Use the authenticated Lambda API (`https://lambda.hola.cloud/api/v0/...`) to create, inspect, update, delete and test lambdas. See the [API reference](/docs/lambda/v1/api-reference/).

## Use Cases

- **HTTP APIs**: small request handlers backed by HolaCloud services (InceptionDB, Files...).
- **Webhooks**: receive third-party events on a route of your project's host, such as `POST /webhooks/github`.
- **Static Responses**: serve HTML, CSS, or client-side JavaScript with the static languages.
- **Websites with a backend**: a `static` router for the site and a `lambda` router for `/api` on the same host.

## Lambda Fields

Lambda records use these fields: `id`, `created_timestamp`, `owner`, `project_id`, `name`, `language`, `code`, `method`, and `path`.

## Projects and Permissions

A lambda belongs to the project of the identity that created it (`project_id`). Any identity of the project (a member's session or a project API key) can read and run it; creating, modifying and deleting lambdas needs the owner role (today every member is an owner). Lambdas created before projects are only available to their `owner`, with a user session. See [Projects, API keys and identity](/docs/platform/identity/).

## Runtime

A JavaScript lambda is a script that reads the request and writes the response with functions of the runtime:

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

The full list of functions and limits is in the [JavaScript runtime](/docs/lambda/v1/runtime/) reference.

To deploy lambdas together with a static website, databases and routes, use the [hola CLI](/docs/cli/).
