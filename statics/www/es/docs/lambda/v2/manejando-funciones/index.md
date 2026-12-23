<h1>Manejando Funciones Lambda</h1>

Después de crear una lambda, usa la API de Lambda para consultarla, actualizar sus campos, listar las lambdas del proyecto o borrarla. Todos los ejemplos usan una API key del proyecto; una sesión de la consola con `X-Project` también funciona (consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/)).

## Estructura de una Función

Una lambda `javascript` es un script que se ejecuta de principio a fin en cada petición. No exporta un manejador: lee la petición y escribe la respuesta con funciones globales.

```javascript
// POST /api/calc  {"a": 1, "op": "+", "b": 2} -> {"result": 3}
function reply(status, data) {
  setHeader("Content-Type", "application/json; charset=utf-8");
  writeStatus(status);
  write(JSON.stringify(data));
}

var input;
try {
  input = JSON.parse(body() || "{}");
} catch (e) {
  input = null;
}

if (!input || typeof input.a !== "number" || typeof input.b !== "number") {
  reply(400, { error: "a and b must be numbers" });
} else if (input.op === "+") {
  reply(200, { result: input.a + input.b });
} else {
  reply(400, { error: "unsupported operation" });
}
```

Todas las funciones (`body`, `param`, `query`, `auth`, `fetch`, `hola.fetch`, `console`...) están en [Runtime JavaScript](../runtime/).

Los lenguajes estáticos (`static-html`, `static-css` y `static-js`) sirven `code` tal cual en su método y su ruta, con el `Content-Type` `text/html`, `text/css` o `text/javascript`.

## Actualizar una Lambda

`PATCH /api/v0/lambdas/{lambda_id}` cambia solo los campos que envíes: `name`, `language`, `code`, `method`, `path`.

```bash
curl -X PATCH "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"method": "POST", "path": "/api/hello", "code": "write(\"Hello, \" + body());"}'
```

La respuesta es la lambda actualizada. El cambio se sirve al momento: el método y la ruta anteriores dejan de responder. Si el nuevo `code` no compila, la lambda no cambia y la respuesta es `400` con el error, por ejemplo:

```json
{"error": {"code": "lambda_compile_error", "message": "the code does not compile: SyntaxError: (anonymous): Line 1:25 Unexpected token ;", "hint": "...", "docs_url": "..."}}
```

## Ver los Detalles de una Lambda

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Listar Todas las Lambdas

Lista las lambdas del proyecto (sin su código):

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Borrar una Lambda

```bash
curl -X DELETE "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

La respuesta es la lambda borrada, y su ruta deja de responder al momento.

## Permisos

Cualquier identidad del proyecto puede leer y ejecutar sus lambdas; crearlas, actualizarlas y borrarlas requiere el rol owner. Una lambda de otro proyecto responde `403 forbidden`. Consulta la [referencia de la API](../api-reference/) para ver todos los endpoints y errores.
