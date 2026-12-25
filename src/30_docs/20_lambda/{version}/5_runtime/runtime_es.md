# Runtime JavaScript

Una lambda `javascript` es un **script**, no un módulo: no exporta ningún manejador. En cada petición el runtime crea una VM JavaScript nueva, ejecuta el script de principio a fin y envía lo que haya escrito. La petición se lee y la respuesta se escribe con funciones globales.

```javascript
// GET /api/greet/{name}?lang=es
var name = param("name");
var greeting = query("lang") === "es" ? "Hola" : "Hello";

setHeader("Content-Type", "application/json; charset=utf-8");
write(JSON.stringify({ message: greeting + ", " + name }));
```

## El lenguaje

- El motor es [goja](https://github.com/dop251/goja), un motor ECMAScript 5.1 con buena parte de ES2015+ (`let`/`const`, funciones flecha, template literals, clases, `Map`/`Set`...). El script se ejecuta en **modo estricto**.
- No hay `import`, `export` ni `require`, ni paquetes npm, ni APIs de Node.js o del navegador: solo los objetos estándar (`JSON`, `Math`, `Date`, `RegExp`...) y las funciones de esta página.
- Cada petición recibe una VM nueva: las variables globales no se conservan entre peticiones. Guarda el estado en un servicio de la plataforma (por ejemplo InceptionDB con `hola.fetch`).
- Todo es síncrono: `fetch` y `hola.fetch` devuelven la respuesta directamente. No hay `setTimeout`, y ninguna función del runtime devuelve una `Promise`. Un error dentro de una función `async` que nadie captura termina la lambda como cualquier otro: `500 lambda_error`, y su traza en los logs.

## Petición

| Función | Devuelve |
|---|---|
| `method()` | El método HTTP, como `"GET"` |
| `host()` | El host al que llamó el cliente (`X-Forwarded-Host`, lo pone Glue) |
| `param(name)` | Un parámetro de ruta: `param("id")` para una lambda con la ruta `/items/{id}`; `param("*")` para el resto de la ruta en una ruta `/files/*`. `""` si no existe |
| `query(name)` | El primer valor de un parámetro de la query string, o `""` |
| `header(name)` | El primer valor de una cabecera de la petición (sin distinguir mayúsculas), o `""` |
| `headers()` | Todas las cabeceras de la petición, un objeto de arrays: `{"Content-Type": ["application/json"], ...}` |
| `body()` | El cuerpo de la petición como string. Solo se puede leer **una vez**: una segunda llamada devuelve `""`, así que guárdalo en una variable |
| `bodyBytes()` | El cuerpo de la petición como `Uint8Array`, para imágenes y otros datos binarios. Se puede llamar varias veces, antes o después de `body()` |
| `clientIp()` | La dirección IP del cliente, puesta por Glue: el cliente no puede falsificarla. No uses el primer valor de `X-Forwarded-For`, que lo elige el cliente |
| `auth()` | El llamante verificado por Glue, o `null` (ver más abajo) |
| `requestId()` | El request id de la invocación, el mismo que `header("X-Request-Id")` y el de sus logs |

```javascript
var input;
try {
  input = JSON.parse(body() || "{}");
} catch (e) {
  input = null;
}
```

## Respuesta

| Función | Efecto |
|---|---|
| `write(...values)` | Añade los valores al cuerpo de la respuesta como texto. Serializa los objetos con `JSON.stringify`. Un `Uint8Array` o un `ArrayBuffer` se escribe como bytes |
| `writeStatus(code)` | Fija el código de estado. Llámala antes del primer `write`; por defecto es `200` |
| `setHeader(name, value)` | Fija una cabecera de la respuesta, sustituyendo los valores anteriores. Llámala antes del primer `write` |
| `addHeader(name, value)` | Añade un valor a una cabecera de la respuesta, como un segundo `Set-Cookie` |

Sin `Content-Type`, el tipo se deduce de los primeros bytes escritos (`text/plain; charset=utf-8` para texto plano). Fíjalo explícitamente para JSON.

`json(status, data)` escribe una respuesta JSON completa: el estado, el `Content-Type` y los datos serializados.

```javascript
json(200, { message: "Hola" });
```

### Enviar un archivo: `hola.sendFile`

`hola.sendFile(bucket, path)` responde con un archivo de un bucket del proyecto, de cualquier tamaño: no pasa por la memoria de la lambda ni cuenta para los límites de 1 MiB y 10 segundos.

```javascript
// GET /files/{name}
hola.sendFile("uploads", decodeURIComponent(param("name")));
```

- `bucket` es el nombre del bucket o su id (`"${bucket.uploads}"`).
- Se envían el tipo, el tamaño y el `ETag` del archivo, y funcionan `Range` e `If-None-Match`. Las cabeceras puestas antes con `setHeader` tienen prioridad.
- Si el archivo no existe responde `404` `file_not_found`. Para responder otra cosa: `hola.sendFile(bucket, path, { notFound: function () { json(404, { error: "no photo" }); } })`.
- Una transferencia dura como mucho 10 minutos, o 60 segundos sin avanzar, y un reinicio de la plataforma puede cortarla: el cliente recibe menos bytes que `Content-Length` y puede continuar con `Range`.
- Comprueba quién puede leer el archivo **antes** de la llamada: la lambda lee todos los buckets de su proyecto.
- Los archivos HTML, SVG y XML se envían con `Content-Security-Policy: sandbox`, para que una página subida no pueda actuar como tu app.

## Llamar a servicios HTTP: `fetch`

`fetch(url, options)` hace una petición HTTP y vuelve cuando llega la respuesta:

```javascript
var r = fetch("https://api.example.com/items", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ name: "first" }),
});
if (r.error || r.statusCode >= 300) {
  console.error("request failed: " + (r.error || r.statusCode + " " + r.body));
}
```

- `options` es opcional: `method` (`"GET"` por defecto), `headers` (un objeto de strings), `body` (un string, `Uint8Array` o `ArrayBuffer`) y `responseType: "bytes"` para recibir `body` como `Uint8Array`.
- Devuelve `{status, statusCode, body}`, como `{"status": "200 OK", "statusCode": 200, "body": "..."}`, con el cuerpo como string; o `{error}` cuando la petición no se pudo hacer. Nunca lanza excepciones: comprueba `error`.
- Límites: 10 segundos por petición; cabeceras de respuesta de hasta 4 KiB; un cuerpo de hasta 1 MiB. Por encima, el resultado es solo `{error: "response payload too big", upstreamStatusCode: 200}`: sin `statusCode` ni `body`. Para entregar un archivo grande usa `hola.sendFile`.
- Se rechazan las direcciones IP privadas, de loopback y multicast.
- Cada petición lleva `X-Hola-Recursion`, incrementada en uno. Una lambda invocada con un valor de 3 o más no puede usar `fetch` (`error: "recursion limit reached"`), así que las lambdas que se llaman entre sí no pueden entrar en un bucle infinito.

## Llamar a la plataforma: `hola`

| Función | Devuelve |
|---|---|
| `hola.url(service)` | La URL de un servicio de la plataforma: `hola.url("inceptiondb")` es `https://inceptiondb.hola.cloud` |
| `hola.token()` | Una credencial de workload `holawl1...` del propio proyecto de la lambda |
| `hola.fetch(service, path, options)` | `fetch(hola.url(service) + path, options)` con `Authorization: Bearer <hola.token()>` |

```javascript
var r = hola.fetch("inceptiondb", "/v1/databases", { method: "GET" });
write(r.body);
```

El proyecto es siempre el de la lambda, nunca el del llamante. `hola.token()` y `hola.fetch` lanzan un error JavaScript cuando no hay credencial (por ejemplo, en una lambda creada antes de los proyectos). Los detalles están en [Identidad de workloads](/es/docs/plataforma/identidad-de-workloads/).

## La base de datos: `hola.db`

`hola.db(name).collection(name)` lee y escribe en [InceptionDB](/es/docs/inceptiondb/) con la credencial del proyecto de la lambda. `name` es el nombre de una base de datos del proyecto (`databases:` en `hola.yaml`) o su id.

```javascript
var customers = hola.db("main").collection("customers");

customers.insert({ id: uuid(), name: "Ada", mrr: 120 });
var best = customers.find({ filter: { mrr: { $gte: 100 } }, limit: 50 });
json(200, { customers: best });
```

| Función | Devuelve |
|---|---|
| `insert(doc)`, `insert([doc, ...])` | El documento guardado, o un array de ellos |
| `find(query)` | Un array de documentos, `[]` si nada coincide. `query` es el cuerpo de [`:find`](/es/docs/inceptiondb/v1/consultas/): `filter`, `index`, `reverse`, `skip`, `limit`... **`limit` es 1 si no lo indicas, como en la API** (`-1`: todos) |
| `findOne(query)` | El primer documento, o `null` |
| `patch({filter, patch, limit})` | Los documentos cambiados. **Solo 1 si no indicas `limit`** (`-1`: todos) |
| `remove({filter, limit})` | Los documentos borrados. **Solo 1 si no indicas `limit`** (`-1`: todos) |

Si la llamada falla, lanzan un error con `code` (como `database_not_found` o `invalid_filter`) y `status`. Si no lo capturas, el cliente recibe un `500` y el error queda en los logs del proyecto. Una respuesta de más de 1 MiB lanza `response_too_big`: usa un `limit` menor.

## Configuración y secretos: `hola.config` y `hola.secret`

Cada proyecto tiene una configuración y unos secretos, que guarda Glue. Las lambdas los leen en ejecución:

| Función | Devuelve |
|---|---|
| `hola.config(name)` | El valor de la entrada `name` de la configuración del proyecto (un string), o `undefined` si no existe |
| `hola.secret(name)` | El valor del secreto `name` del proyecto (un string), o `undefined` si no existe |

```javascript
var greeting = hola.config("WELCOME") || "Hello";
var token = hola.secret("ADMIN_TOKEN");
if (token === undefined) {
  writeStatus(503);
  write("ADMIN_TOKEN is not set");
} else if (header("Authorization") !== "Bearer " + token) {
  writeStatus(401);
  write("wrong token");
} else {
  write(greeting + ", admin");
}
```

- Los valores se leen una vez por invocación y se guardan en caché **30 segundos** por lambda: un cambio llega a las lambdas en 30 segundos, sin redesplegarlas.
- Los nombres siguen `^[A-Z_][A-Z0-9_]{0,63}$`. Un nombre no válido, o un error de Glue, lanza un error JavaScript con el código y el mensaje de Glue (nunca un valor).
- Nunca escribas un secreto en una respuesta ni en una línea de log. Como red de seguridad, los valores leídos con `hola.secret()` (de 6 caracteres o más) aparecen como `[secret]` en la salida de consola de la lambda y en los logs del proyecto; los valores que transformes (por ejemplo, codificados) no se detectan.
- Se definen con la [CLI hola](/es/docs/cli/manifiesto/): `config:` en `hola.yaml` (no secreto, versionado en git) y `hola secrets set NAME` para los secretos (cifrados, de solo escritura: ninguna API los devuelve). La API de proyectos tiene las mismas operaciones: `PUT https://projects.hola.cloud/v0/projects/{project_id}/config/{KEY}` y `.../secrets/{NAME}` con `{"value": "..."}`.
- Los mismos valores llegan como variables de entorno a los contenedores de [Run](/es/docs/run/) del proyecto.
- En los runners locales (`lc run`, `lc start`), salen de las variables de entorno `HOLA_CONFIG_<NAME>` y `HOLA_SECRET_<NAME>`.

## El llamante: `auth()`

`auth()` devuelve la identidad que Glue verificó para la petición, o `null` en las peticiones anónimas:

```json
{
  "user": {"id": "user-123", "nick": "ana", "email": "ana@example.com", "picture": "https://..."},
  "kind": "user",
  "subject": "user-123",
  "project": "",
  "route_project": "project-123",
  "roles": [],
  "request_id": "req-5f2c9a7d1e3b4c6a8f0e2d1c"
}
```

- `kind` es `user`, `apikey`, `workload` o `service`. Con una API key, `user.id` es el `subject` (`apikey:<id>`) y hay un objeto `api_key` (`id`, `name`, `owner_id`).
- `route_project` es el proyecto cuyo host se llamó; `project` y `roles` son el proyecto sobre el que actúa el llamante, si lo hay.
- Una ruta pública la puede llamar cualquiera: comprueba `auth()` en la lambda cuando solo algunos llamantes estén permitidos. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

El token de identidad firmado nunca es visible para la lambda.

## Logs: `console`

`console.log`, `console.info`, `console.warn`, `console.error` y `console.debug` envían sus argumentos a los [logs del proyecto](/es/docs/plataforma/logs-del-proyecto/) con `source: lambda`, el id de la lambda como `resource_id` y el `request_id`. Las excepciones no capturadas, los timeouts y los errores de compilación también se registran ahí. Cada mensaje se trunca a 16 KiB y cada invocación envía como máximo 200 líneas de consola.

## Otras funciones

| Función | |
|---|---|
| `uuid()` | Un UUID aleatorio (versión 4), como `"0b6f7c1e-..."` |
| `btoa(text)` / `atob(base64)` | Codificación y decodificación Base64 estándar (`atob` devuelve `""` si la entrada no es válida) |
| `sleep(duration)` | Espera, con una duración de Go como `"200ms"` o `"1s"`. Como máximo 1 segundo por llamada |

## Hashes y firmas

| Función | |
|---|---|
| `hola.sha256(data, encoding)` | SHA-256 |
| `hola.hmacSha256(key, data, encoding)` | HMAC-SHA256, para firmar o comprobar webhooks. Una clave vacía o ausente lanza un error |
| `hola.timingSafeEqual(a, b)` | Compara dos secretos sin revelar, por el tiempo que tarda, en qué difieren. Dos strings vacíos son iguales |
| `hola.randomBytes(n, encoding)` | Bytes aleatorios seguros, para tokens: un `Uint8Array` salvo que indiques una codificación. `Math.random()` no sirve para eso |

Reciben texto (como UTF-8) o bytes. `encoding` es `"hex"` (por defecto en los hashes), `"base64"`, `"base64url"` o `"bytes"`.

```javascript
var expected = hola.hmacSha256(hola.secret("WEBHOOK_SECRET"), bodyBytes());
if (!hola.timingSafeEqual(expected, header("X-Signature"))) {
  json(401, { error: "bad signature" });
}
```

## Datos binarios

Los strings de `body()` y `fetch` conservan todos los bytes solo mientras no los toques: al leerlos, los bytes que no son UTF-8 aparecen como `U+FFFD` y `length` no es el tamaño. Usa `bodyBytes()` y `responseType: "bytes"` para datos binarios.

```javascript
var image = bodyBytes();
hola.fetch("files", "/v1/buckets/${bucket.uploads}/files/photo.jpg", { method: "PUT", body: image });
```

## Paquetes npm

Empaqueta la lambda y sus paquetes en un solo archivo, con [esbuild](https://esbuild.github.io/), y usa ese archivo en `hola.yaml`:

```bash
npx esbuild src/render.js --bundle --format=iife --target=es2015 --minify --outfile=api/render.js
```

Escribe el código de la lambda en `src/render.js` con sus líneas `import`: las funciones globales de esta página están disponibles como siempre. Usa `es2015`: los targets más nuevos dejan pasar sintaxis que el runtime no tiene. No funcionan los paquetes que necesitan Node.js, el DOM, `setTimeout`, `URL`, `TextEncoder`, `Intl` o `BigInt`, ni `\p{L}` y los grupos con nombre en expresiones regulares.

## Expresiones regulares lentas

Un bucle de `exec`, `test` o `matchAll` sobre un texto largo con caracteres no ASCII tarda un tiempo que crece con el cuadrado de su longitud: 0,6 s para 160 KB, 2,5 s para 320 KB. `text.match(/.../g)`, `text.replace(/.../g, fn)` y `split` hacen lo mismo en milisegundos.

## Límites y errores

- Una invocación puede durar **10 segundos**; después se interrumpe. También se interrumpe cuando el cliente cierra la conexión.
- Si el script falla antes de escribir nada, el cliente recibe un error JSON: `500` `lambda_error` si hay una excepción no capturada, `504` `lambda_timeout` si se agota el tiempo. Nunca incluye la excepción, solo un `request_id`: `hola logs --request-id <id>` la muestra. Si ya se había escrito algo, eso es lo que recibe el cliente.
- Un script que termina sin escribir nada responde un `200` vacío.
- Un script que no compila responde `500` `lambda_compile_error` en su ruta; el error de compilación va a los logs del proyecto. Crear o cambiar una lambda con código que no compila se rechaza con `400` `lambda_compile_error`, y `hola validate` lo detecta antes de desplegar.
