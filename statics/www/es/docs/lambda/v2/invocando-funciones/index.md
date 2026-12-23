<h1>Invocando Funciones Lambda</h1>

Las lambdas se invocan en los hosts de su proyecto, por método y ruta. La API de Lambda tiene además endpoints para probar una lambda por su id.

## En los Hosts de tu Proyecto

Un [router `lambda`](/es/docs/plataforma/enrutado/) envía las peticiones de un host (o de algunos prefijos de ruta) a las lambdas del proyecto. Glue no reescribe la ruta, así que la ruta de la lambda debe incluir el prefijo del router: con un router en `/api`, una lambda con la ruta `/api/items/{id}` responde a `https://app.example.com/api/items/42`.

```bash
curl -X POST "https://app.example.com/api/calc" \
  -H "Content-Type: application/json" \
  -d '{"a": 1, "op": "+", "b": 2}'
```

Estas rutas son **públicas**: no hacen falta credenciales. Cuando el llamante tiene una sesión o credenciales, `auth()` devuelve su identidad verificada (si no, `null`), así que la lambda decide qué permite. Consulta [Runtime JavaScript](../runtime/).

### Cómo Coinciden las Rutas

| Ruta de la lambda | Coincide | No coincide |
|---|---|---|
| `/api/hello` | `/api/hello` | `/api/hello/`, `/api/Hello`, `/api` |
| `/api/items/{id}` | `/api/items/42` (`param("id")` es `"42"`) | `/api/items`, `/api/items/42/x` |
| `/files/*` | `/files/a/b.txt` (`param("*")` es `"a/b.txt"`) | `/files` |

- Las rutas se comparan segmento a segmento y distinguen mayúsculas. Una `/` final es otra ruta.
- `{name}` coincide con exactamente un segmento; `*` al final coincide con el resto de la ruta.
- `method` debe ser el método exacto en mayúsculas (`GET`, `POST`...), o `*` para cualquier método.
- La query string no forma parte de la ruta: léela con `query(name)`.
- Si dos lambdas del proyecto tienen el mismo método y la misma ruta, responde la más reciente.
- Una lambda sin `method` o sin `path` no se sirve.
- Cuando ninguna lambda sirve la ruta, la respuesta es `404` `lambda_not_found`; cuando la ruta existe con otros métodos, `405` `method_not_allowed` con la cabecera `Allow`. Una petición `HEAD` la sirve la lambda de `GET`.
- Una lambda que falla antes de escribir la respuesta responde `500` `lambda_error`, o `504` `lambda_timeout`; una cuyo código no compila, `500` `lambda_compile_error`.

Estos errores son JSON, con el `request_id` para encontrar los detalles en los logs del proyecto:

```json
{"error": {"code": "lambda_not_found", "message": "no lambda of this project serves GET /api/helo", "hint": "...", "docs_url": "...", "request_id": "req-..."}}
```

### Webhooks

Apunta el servicio externo a una ruta de tu host, por ejemplo `https://app.example.com/webhooks/github` para una lambda con método `POST` y ruta `/webhooks/github`. Verifica la petición dentro de la lambda (por ejemplo, un secreto compartido en una cabecera), porque la ruta es pública.

## Probar una Lambda por su Id

La API de Lambda ejecuta una lambda por su id. Estos endpoints requieren credenciales del proyecto de la lambda (una API key, o una sesión con `X-Project`) y aceptan cualquier método; la query string, las cabeceras y el cuerpo se pasan a la lambda. Aquí los parámetros de ruta están vacíos: `param()` devuelve `""`.

`/api/v0/run/{lambda_id}` devuelve la salida y los logs de consola como JSON:

```bash
curl -X POST "https://lambda.hola.cloud/api/v0/run/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"a": 1, "op": "+", "b": 2}'
```

```json
{"body": "{\"result\":3}", "elapsed": "2.1ms", "logs": [{"level": "LOG", "text": "calc 1 + 2 = 3", "timestamp": 1766223000123}]}
```

`/run/{lambda_id}` devuelve la respuesta de la lambda tal cual (estado, cabeceras y cuerpo):

```bash
curl -X POST "https://lambda.hola.cloud/run/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"a": 1, "op": "+", "b": 2}'
```

## Vista Previa Mux

`/mux/{project_id}/{path}` en `lambda.hola.cloud` sirve las rutas del proyecto en el host de la API de Lambda, igual que los hosts del proyecto. El editor de la consola lo usa para previsualizar lambdas. Requiere una sesión de usuario y solo sirve las lambdas que creó el usuario que llama (cualquier otra ruta recibe `403 forbidden`): para llamar a las lambdas de un proyecto, usa sus hosts.

## Invocaciones en Curso

`GET /ongoing` lista las invocaciones de las lambdas del proyecto que se están ejecutando en este momento (consulta [Listar Invocaciones en Curso](../api-reference/ongoing/)).

## Límites

Una invocación dura como máximo 10 segundos y recibe una VM JavaScript nueva. `fetch` espera como máximo 10 segundos y lee aproximadamente 1 MiB. Consulta [Runtime JavaScript](../runtime/) para ver los detalles.
