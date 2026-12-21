# Identidad de workloads

El código que se ejecuta en HolaCloud llama a los servicios de la plataforma (InceptionDB, Files, InstantLogs...) sin API keys. La plataforma da a cada lambda y a cada contenedor una **credencial de workload** de corta duración de su propio proyecto, igual que una instancia en la nube obtiene credenciales de su servicio de metadatos.

## Credenciales de workload

Una credencial de workload es un token `holawl1.<payload>.<signature>`, firmado por Glue, que se envía en la cabecera `Authorization`:

```http
Authorization: Bearer holawl1....
```

- Pertenece a un proyecto y a un workload: `lambda:<lambda id>` o `run:<deployment id>`. Glue la convierte en una identidad de tipo `workload` de ese proyecto.
- Dura 15 minutos por defecto (entre 1 y 60 minutos).
- Solo actúa sobre su propio proyecto: en los servicios de la plataforma, un `X-Project` que nombra otro proyecto recibe `403`; en los hosts de otro proyecto, `403`.
- Una credencial inválida o caducada recibe siempre `401`. Una credencial enviada de cualquier otra forma (sin el esquema `Bearer`, como contraseña, en `Api-Key`/`Api-Secret`) se rechaza con `401` en lugar de reenviarse.
- Glue nunca reenvía la cabecera `Authorization` al servicio.
- En los hosts de tu propio proyecto solo se acepta cuando las API keys están activadas en el proyecto; si no, se elimina y la petición sigue como anónima.
- No puede gestionar proyectos: la API de proyectos la rechaza con `403`.

Nunca creas credenciales de workload tú mismo: el servicio de la plataforma que ejecuta tu código se las pide a Glue (`POST https://glue2.hola.cloud/v1/workload-credentials`, reservado a los servicios de la plataforma) y se las entrega.

## En las lambdas: `hola`

El runtime de las lambdas tiene un objeto `hola`:

| Función | Devuelve |
|---|---|
| `hola.url(service)` | La URL de un servicio de la plataforma, como `https://inceptiondb.hola.cloud` para `"inceptiondb"`. `service` debe ser una etiqueta DNS en minúsculas. |
| `hola.token()` | Una credencial de workload `holawl1...` del proyecto de esta lambda. |
| `hola.fetch(service, path, options)` | `fetch(hola.url(service) + path, options)` con `Authorization: Bearer <hola.token()>` añadido. |

```javascript
// lista las bases de datos del proyecto de la lambda
var r = hola.fetch("inceptiondb", "/v1/databases", { method: "GET" });
if (r.error || r.statusCode >= 300) {
  console.error("list failed: " + (r.error || r.body));
}
write(r.body);

// lo mismo, a mano
var r2 = fetch(hola.url("inceptiondb") + "/v1/databases", {
  headers: { Authorization: "Bearer " + hola.token() },
});
```

- El proyecto es siempre el de la lambda, nunca algo que venga del llamante (cabeceras, identidad o dominio).
- `hola.token()` guarda la credencial en caché y la renueva antes de que caduque, así que llamarla en cada petición es barato.
- `hola.fetch` sustituye cualquier `Authorization` de `options.headers`, `path` debe empezar por `/`, y la credencial solo se envía a ese host de la plataforma: las redirecciones a otros dominios no la llevan. Devuelve lo mismo que `fetch` (`status`, `statusCode`, `body`, `error`) y tiene los mismos límites.
- Lanzan un error de JavaScript cuando no hay credencial: por ejemplo `hola.token: workload credentials not configured`, o en una lambda creada antes de los proyectos (no tiene proyecto).
- La credencial es un secreto del proyecto: no la escribas en una respuesta ni en los logs.
- En los runners locales (`lc run`, `lc start`), `hola.url` funciona y `hola.token` y `hola.fetch` lanzan un error (no hay proyecto).

Con la [CLI hola](/es/docs/cli/manifiesto/), el código de las lambdas también recibe al desplegar los ids de los recursos del proyecto (`${db.main}`, `${bucket.uploads}`), así que una lambda no necesita ninguna configuración:

```javascript
var DB = "${db.main}";
var r = hola.fetch("inceptiondb", "/v1/databases/" + DB + "/collections/items:insert", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ id: uuid(), name: "first" }),
});
```

## En los contenedores: `HOLA_TOKEN_URL`

Cada contenedor de Run recibe, además de su propio entorno y sus secretos, estas variables:

| Variable | Valor |
|---|---|
| `HOLA_PROJECT_ID` | El proyecto al que pertenece el servicio |
| `HOLA_DEPLOYMENT_ID` | El id del despliegue (el `resource_id` de sus logs) |
| `HOLA_SERVICE` | El repositorio del servicio, `<project-id>/<app>` |
| `HOLA_DOMAIN` | El dominio de la plataforma, `hola.cloud` |
| `HOLA_API_URL` | La URL base de la plataforma, `https://hola.cloud` |
| `PORT` | El puerto interno, salvo que definas `PORT` tú mismo |
| `HOLA_TOKEN_URL` | El endpoint de metadatos que da credenciales de workload |
| `HOLA_METADATA_SECRET` | El secreto del contenedor para `HOLA_TOKEN_URL` |

Estas variables siempre ganan a una variable o un secreto tuyo con el mismo nombre, así que el contenedor puede fiarse de ellas. `HOLA_TOKEN` está reservada y nunca se define: un token en una variable caducaría mientras el contenedor se ejecuta.

Pide una credencial a `HOLA_TOKEN_URL`, enviando el secreto en la cabecera `X-Hola-Metadata-Secret` (nunca en la query string), y úsala como bearer token:

```sh
TOKEN=$(curl -s -H "X-Hola-Metadata-Secret: $HOLA_METADATA_SECRET" "$HOLA_TOKEN_URL" | jq -r .token)
curl -H "Authorization: Bearer $TOKEN" https://inceptiondb.hola.cloud/v1/databases
```

La respuesta es:

```json
{"token": "holawl1...", "expires_at": 1766224800, "project_id": "project-123", "workload": "run:<deployment id>"}
```

El token devuelto siempre es válido durante al menos dos minutos. Vuelve a pedirlo cuando le quede menos de un minuto o cuando una llamada reciba `401`: es barato, Run lo guarda en caché.

El endpoint solo responde al contenedor al que se le dio, mientras su despliegue sigue vivo:

| Estado | Código | Causa |
|---|---|---|
| 401 | `missing_secret` | Falta la cabecera `X-Hola-Metadata-Secret` |
| 401 | `invalid_secret` | Un secreto incorrecto, o el despliegue ya no está en marcha |
| 403 | `forbidden_source` | La petición no viene de la dirección del propio contenedor |
| 502 | `mint_failed` | Glue no emitió la credencial |

`HOLA_TOKEN_URL` y `HOLA_METADATA_SECRET` solo se definen cuando la instalación de Run tiene activado el endpoint de metadatos y el servicio pertenece a un proyecto.
