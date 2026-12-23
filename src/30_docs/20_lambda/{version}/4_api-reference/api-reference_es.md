# Referencia de la API de Lambda

URL base: `https://lambda.hola.cloud`

## Autenticación

Todos los endpoints salvo `GET /openapi` requieren credenciales, que resuelve Glue: una API key del proyecto (cabeceras `Api-Key` + `Api-Secret`), una sesión de la consola con `X-Project: <project-id>`, o una credencial de workload (`Authorization: Bearer holawl1...`). Las lambdas que crees pertenecen a ese proyecto. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Una sesión sin `X-Project` solo ve las lambdas creadas antes de los proyectos (deprecado). Cualquier identidad del proyecto puede leer y ejecutar sus lambdas; crearlas, modificarlas y borrarlas requiere el rol owner (las API keys del proyecto y los miembros lo tienen).

Las rutas públicas de las lambdas no forman parte de esta API: se sirven en los hosts del proyecto (consulta [Invocando Funciones Lambda](../invocando-funciones/)).

## Objeto Lambda

| Campo | Tipo | Descripción |
|-------|------|-------------|
| `id` | string | Identificador de la lambda (un UUID) |
| `created_timestamp` | number | Fecha de creación, en nanosegundos desde la época Unix |
| `owner` | string | El usuario que la creó (con una API key, el usuario que creó la key) |
| `project_id` | string | El proyecto al que pertenece (vacío en las lambdas creadas antes de los proyectos) |
| `name` | string | Nombre de la lambda |
| `language` | string | `javascript`, `static-html`, `static-css` o `static-js` |
| `code` | string | Código fuente o contenido estático |
| `method` | string | Método HTTP de su ruta, o `*` para cualquier método |
| `path` | string | Ruta HTTP, como `/api/items/{id}` |

## Endpoints

| Método | Ruta | Descripción |
|--------|------|-------------|
| POST | [`/api/v0/lambdas`](create-lambda/) | Crear una lambda |
| GET | [`/api/v0/lambdas`](list-lambdas/) | Listar las lambdas del proyecto |
| GET | [`/api/v0/lambdas/{lambda_id}`](get-lambda/) | Obtener una lambda por id |
| PATCH | [`/api/v0/lambdas/{lambda_id}`](modify-lambda/) | Modificar una lambda |
| DELETE | [`/api/v0/lambdas/{lambda_id}`](delete-lambda/) | Borrar una lambda |
| ANY | [`/api/v0/run/{lambda_id}`](run-lambda-admin/) | Ejecutar una lambda y devolver su salida y sus logs como JSON |
| ANY | [`/run/{lambda_id}`](run-lambda/) | Ejecutar una lambda y devolver su respuesta tal cual |
| ANY | [`/mux/{project_id}/*`](mux-router/) | Previsualizar las rutas del proyecto (solo tus propias lambdas) |
| GET | [`/ongoing`](ongoing/) | Listar las invocaciones en curso de las lambdas del proyecto |
| GET | [`/me`](me/) | La identidad del llamante |
| GET | [`/openapi`](openapi/) | El documento OpenAPI de la API |

## Errores

Los errores de autenticación y de permisos tienen este cuerpo:

```json
{"error": {"code": "forbidden", "message": "lambda '6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b' not allowed", "hint": "select the project the lambda belongs to (X-Project header or a project API key)"}}
```

| Estado | Código | Causa |
|--------|--------|-------|
| 401 | `unauthenticated` | Sin credenciales |
| 403 | `project_required` | Una API key o un workload sin proyecto |
| 403 | `forbidden` | La lambda pertenece a otro proyecto, o falta el rol owner |
| 404 | | `{"error": "Lambda '<id>' not found"}` |
| 400 | `lambda_compile_error` | El código no compila (crear y modificar) |
| 400 | | El código no compila (endpoints de ejecución): `{"error": "<message>"}` |
| 502 | | No se pudo leer o guardar la lambda: `{"error": "<message>"}` |
