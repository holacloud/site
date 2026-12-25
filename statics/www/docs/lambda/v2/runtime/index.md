# JavaScript Runtime

A `javascript` lambda is a **script**, not a module: there is no handler to export. On every request the runtime creates a fresh JavaScript VM, runs the script from top to bottom and sends what it wrote. The request is read and the response is written with global functions.

```javascript
// GET /api/greet/{name}?lang=es
var name = param("name");
var greeting = query("lang") === "es" ? "Hola" : "Hello";

setHeader("Content-Type", "application/json; charset=utf-8");
write(JSON.stringify({ message: greeting + ", " + name }));
```

## The language

- The engine is [goja](https://github.com/dop251/goja), an ECMAScript 5.1 engine with most of ES2015+ (`let`/`const`, arrow functions, template literals, classes, `Map`/`Set`...). The script runs in **strict mode**.
- `import`, `export` and `require` are not available, nor npm packages, nor Node.js or browser APIs: only the standard built-ins (`JSON`, `Math`, `Date`, `RegExp`...) and the functions below.
- Every request gets a new VM: global variables do not survive between requests. Keep state in a platform service (for example InceptionDB with `hola.fetch`).
- Everything is synchronous: `fetch` and `hola.fetch` return the response directly. There is no `setTimeout`, and no runtime function returns a `Promise`. An error inside an `async` function that nobody handles ends the lambda like any other: `500 lambda_error`, and its trace in the logs.

## Request

| Function | Returns |
|---|---|
| `method()` | The HTTP method, such as `"GET"` |
| `host()` | The host the client called (`X-Forwarded-Host`, set by Glue) |
| `param(name)` | A path parameter: `param("id")` for a lambda with the path `/items/{id}`; `param("*")` for the rest of the path of a `/files/*` path. `""` if there is none |
| `query(name)` | The first value of a query string parameter, or `""` |
| `header(name)` | The first value of a request header (case-insensitive), or `""` |
| `headers()` | All the request headers, an object of arrays: `{"Content-Type": ["application/json"], ...}` |
| `body()` | The request body as a string. It can only be read **once**: a second call returns `""`, so keep it in a variable |
| `bodyBytes()` | The request body as a `Uint8Array`, for images and other binary data. It can be called several times, before or after `body()` |
| `clientIp()` | The IP address of the client, set by Glue: a client cannot forge it. Do not use the first value of `X-Forwarded-For`, which the client chooses |
| `auth()` | The caller verified by Glue, or `null` (see below) |
| `requestId()` | The request id of the invocation, the same as `header("X-Request-Id")` and the one in its logs |

```javascript
var input;
try {
  input = JSON.parse(body() || "{}");
} catch (e) {
  input = null;
}
```

## Response

| Function | Effect |
|---|---|
| `write(...values)` | Appends the values to the response body as text. Serialize objects with `JSON.stringify`. A `Uint8Array` or an `ArrayBuffer` is written as raw bytes |
| `writeStatus(code)` | Sets the status code. Call it before the first `write`; by default it is `200` |
| `setHeader(name, value)` | Sets a response header, replacing previous values. Call it before the first `write` |
| `addHeader(name, value)` | Adds a value to a response header, such as a second `Set-Cookie` |

Without `Content-Type`, the type is guessed from the first bytes written (`text/plain; charset=utf-8` for plain text). Set it explicitly for JSON.

`json(status, data)` writes a whole JSON response: the status, the `Content-Type` and the serialized data.

```javascript
json(200, { message: "Hello" });
```

### Send a file: `hola.sendFile`

`hola.sendFile(bucket, path)` answers with a file of a bucket of the project, of any size: it does not go through the memory of the lambda, nor counts for the 1 MiB and 10 second limits.

```javascript
// GET /files/{name}
hola.sendFile("uploads", decodeURIComponent(param("name")));
```

- `bucket` is the name of the bucket or its id (`"${bucket.uploads}"`).
- The type, size and `ETag` of the file are sent, and `Range` and `If-None-Match` work. Headers set before with `setHeader` win.
- A missing file answers `404` `file_not_found`. To answer something else: `hola.sendFile(bucket, path, { notFound: function () { json(404, { error: "no photo" }); } })`.
- A transfer lasts at most 10 minutes, or 60 seconds without progress, and a restart of the platform can cut it: the client gets fewer bytes than `Content-Length` and can go on with `Range`.
- Check who may read the file **before** the call: the lambda reads every bucket of its project.
- HTML, SVG and XML files are sent with `Content-Security-Policy: sandbox`, so that an uploaded page cannot act as your app.

## Calling HTTP services: `fetch`

`fetch(url, options)` makes an HTTP request and returns when the response arrives:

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

- `options` is optional: `method` (`"GET"` by default), `headers` (an object of strings), `body` (a string, `Uint8Array` or `ArrayBuffer`) and `responseType: "bytes"` to get `body` as a `Uint8Array`.
- It returns `{status, statusCode, body}`, such as `{"status": "200 OK", "statusCode": 200, "body": "..."}`, with the body as a string; or `{error}` when the request could not be made. It never throws: check `error`.
- Limits: 10 seconds per request; response headers up to 4 KiB; a body up to 1 MiB. Over that, the result is only `{error: "response payload too big", upstreamStatusCode: 200}`: no `statusCode` and no `body`. To pass on a large file use `hola.sendFile`.
- Private, loopback and multicast IP addresses are refused.
- Every request carries `X-Hola-Recursion`, increased by one. A lambda invoked with a value of 3 or more cannot `fetch` (`error: "recursion limit reached"`), so lambdas calling each other cannot loop forever.

## Calling the platform: `hola`

| Function | Returns |
|---|---|
| `hola.url(service)` | The URL of a platform service: `hola.url("inceptiondb")` is `https://inceptiondb.hola.cloud` |
| `hola.token()` | A workload credential `holawl1...` of the lambda's own project |
| `hola.fetch(service, path, options)` | `fetch(hola.url(service) + path, options)` with `Authorization: Bearer <hola.token()>` |

```javascript
var r = hola.fetch("inceptiondb", "/v1/databases", { method: "GET" });
write(r.body);
```

The project is always the lambda's, never the caller's. `hola.token()` and `hola.fetch` throw a JavaScript error when there is no credential (for example, for a lambda created before projects). The details are in [Workload identity](/docs/platform/workload-identity/).

## The database: `hola.db`

`hola.db(name).collection(name)` reads and writes [InceptionDB](/docs/inceptiondb/) with the credential of the lambda's project. `name` is the name of a database of the project (`databases:` in `hola.yaml`) or its id.

```javascript
var customers = hola.db("main").collection("customers");

customers.insert({ id: uuid(), name: "Ada", mrr: 120 });
var best = customers.find({ filter: { mrr: { $gte: 100 } }, limit: 50 });
json(200, { customers: best });
```

| Function | Returns |
|---|---|
| `insert(doc)`, `insert([doc, ...])` | The stored document, or an array of them |
| `find(query)` | An array of documents, `[]` when nothing matches. `query` is the body of [`:find`](/docs/inceptiondb/v1/querying/): `filter`, `index`, `reverse`, `skip`, `limit`... **`limit` is 1 unless you give one, as in the API** (`-1`: all) |
| `findOne(query)` | The first document, or `null` |
| `patch({filter, patch, limit})` | The documents changed. **Only 1 unless you give a `limit`** (`-1`: all) |
| `remove({filter, limit})` | The documents deleted. **Only 1 unless you give a `limit`** (`-1`: all) |

When the call fails they throw an error with `code` (such as `database_not_found` or `invalid_filter`) and `status`. If you do not catch it, the client gets a `500` and the error is in the project logs. A response over 1 MiB throws `response_too_big`: use a smaller `limit`.

## Configuration and secrets: `hola.config` and `hola.secret`

Every project has a configuration and secrets, stored by Glue. Lambdas read them at run time:

| Function | Returns |
|---|---|
| `hola.config(name)` | The value of the project configuration entry `name` (a string), or `undefined` if there is none |
| `hola.secret(name)` | The value of the project secret `name` (a string), or `undefined` if there is none |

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

- Values are read once per invocation and cached for **30 seconds** per lambda: a change reaches the lambdas within 30 seconds, without redeploying them.
- Names follow `^[A-Z_][A-Z0-9_]{0,63}$`. An invalid name, or an error of Glue, throws a JavaScript error with Glue's code and message (never a value).
- Never write a secret into a response or a log line. As a safety net, values read with `hola.secret()` (6 characters or more) appear as `[secret]` in the console output of the lambda and in the project logs; values that you transform (for example, encoded) are not detected.
- Set them with the [hola CLI](/docs/cli/manifest/): `config:` in `hola.yaml` (not secret, versioned in git) and `hola secrets set NAME` for secrets (encrypted, write-only: no API returns them). The Projects API has the same operations: `PUT https://projects.hola.cloud/v0/projects/{project_id}/config/{KEY}` and `.../secrets/{NAME}` with `{"value": "..."}`.
- The same values reach the project's [Run](/docs/run/) containers as environment variables.
- In the local runners (`lc run`, `lc start`), they come from the environment variables `HOLA_CONFIG_<NAME>` and `HOLA_SECRET_<NAME>`.

## The caller: `auth()`

`auth()` returns the identity Glue verified for the request, or `null` for anonymous requests:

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

- `kind` is `user`, `apikey`, `workload` or `service`. For an API key, `user.id` is the `subject` (`apikey:<id>`) and there is an `api_key` object (`id`, `name`, `owner_id`).
- `route_project` is the project whose host was called; `project` and `roles` are the project the caller acts on, if any.
- A public route is called by anyone: check `auth()` in the lambda when only some callers are allowed. See [Projects, API keys and identity](/docs/platform/identity/).

The signed identity token is never visible to the lambda.

## Logs: `console`

`console.log`, `console.info`, `console.warn`, `console.error` and `console.debug` send their arguments to the [project logs](/docs/platform/project-logs/) with `source: lambda`, the lambda id as `resource_id` and the `request_id`. Uncaught exceptions, timeouts and compilation errors are logged there too. Each message is truncated at 16 KiB and each invocation sends at most 200 console lines.

## Other functions

| Function | |
|---|---|
| `uuid()` | A random UUID (version 4), such as `"0b6f7c1e-..."` |
| `btoa(text)` / `atob(base64)` | Standard Base64 encoding and decoding (`atob` returns `""` for invalid input) |
| `sleep(duration)` | Waits, with a Go duration such as `"200ms"` or `"1s"`. At most 1 second per call |

## Hashes and signatures

| Function | |
|---|---|
| `hola.sha256(data, encoding)` | SHA-256 |
| `hola.hmacSha256(key, data, encoding)` | HMAC-SHA256, to sign or to check webhooks. An empty or missing key throws an error |
| `hola.timingSafeEqual(a, b)` | Compares two secrets without revealing by the time it takes where they differ. Two empty strings are equal |
| `hola.randomBytes(n, encoding)` | Secure random bytes, for tokens: a `Uint8Array` unless you give an encoding. `Math.random()` is not valid for that |

They take text (as UTF-8) or bytes. `encoding` is `"hex"` (default of the hashes), `"base64"`, `"base64url"` or `"bytes"`.

```javascript
var expected = hola.hmacSha256(hola.secret("WEBHOOK_SECRET"), bodyBytes());
if (!hola.timingSafeEqual(expected, header("X-Signature"))) {
  json(401, { error: "bad signature" });
}
```

## Binary data

The strings of `body()` and `fetch` keep every byte only while you do not touch them: when read, bytes that are not UTF-8 look like `U+FFFD` and `length` is not the size. Use `bodyBytes()` and `responseType: "bytes"` for binary data.

```javascript
var image = bodyBytes();
hola.fetch("files", "/v1/buckets/${bucket.uploads}/files/photo.jpg", { method: "PUT", body: image });
```

## npm packages

Bundle the lambda and its packages in one file, with [esbuild](https://esbuild.github.io/), and use that file in `hola.yaml`:

```bash
npx esbuild src/render.js --bundle --format=iife --target=es2015 --minify --outfile=api/render.js
```

Write the code of the lambda in `src/render.js` with its `import` lines: the globals of this page are available as usual. Use `es2015`: newer targets let through syntax that the runtime does not have. Packages that need Node.js, the DOM, `setTimeout`, `URL`, `TextEncoder`, `Intl` or `BigInt` do not work, and in regular expressions `\p{L}` and named groups do not either.

## Slow regular expressions

A loop of `exec`, `test` or `matchAll` over a long text with non-ASCII characters takes a time that grows with the square of its length: 0.6 s for 160 KB, 2.5 s for 320 KB. `text.match(/.../g)`, `text.replace(/.../g, fn)` and `split` do the same in milliseconds.

## Limits and errors

- An invocation can run for **10 seconds**; then it is interrupted. It is also interrupted when the client closes the connection.
- If the script fails before writing anything, the client gets a JSON error: `500` `lambda_error` for an uncaught exception, `504` `lambda_timeout` for a timeout. It never includes the exception, only a `request_id`: `hola logs --request-id <id>` shows it. If something was already written, that is what the client gets.
- A script that ends without writing anything answers an empty `200`.
- A script that does not compile answers `500` `lambda_compile_error` on its route; the compilation error goes to the project logs. Creating or changing a lambda with code that does not compile is refused with `400` `lambda_compile_error`, and `hola validate` finds it before deploying.
