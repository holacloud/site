# Colecciones y claves

## Colecciones

Una colección es un conjunto de claves de tu proyecto. Su nombre empieza por una letra o un dígito y puede contener letras, dígitos, `_`, `-` y `.`. KVNode la guarda como `<project-id>.<name>` con 128 caracteres como máximo en total, así que con los ids de proyecto habituales el nombre puede tener unos 80 caracteres; los nombres más largos reciben `400 invalid_collection`.

| Operación | Petición |
|---|---|
| Crear (idempotente) | `POST /v1/collections/{collection}` |
| Listar las colecciones del proyecto | `GET /v1/collections` |
| Borrar con todas sus claves | `DELETE /v1/collections/{collection}` |

```bash
curl "https://kvnode.hola.cloud/v1/collections" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"collections": ["sessions", "settings"]}
```

Escribir una clave en una colección que no existe la crea. Borrar una colección no se puede deshacer; mientras haya escrituras pendientes en ella responde `409 collection_busy`.

## Claves

Todo lo que va después de `/keys/` en la ruta es la clave: cualquier cadena UTF-8 no vacía de hasta 4096 bytes. Las claves pueden contener `/` (`users/42/profile`). Codifica con porcentajes los caracteres que tienen significado en las URL, como `?`, `#`, `%` o los espacios.

Los valores son cualquier valor JSON de hasta 1 MiB: objetos, arrays, cadenas, números, booleanos o `null`. El cuerpo de la escritura debe ser exactamente `{"value": ...}`; cualquier otro campo se rechaza con `400 invalid_json`.

## Listado y paginación

`GET /v1/collections/{collection}/keys` devuelve las claves en orden lexicográfico, con sus valores:

| Parámetro | Descripción |
|---|---|
| `prefix` | Solo las claves que empiezan por él |
| `start` | Empieza en esta clave (incluida) |
| `limit` | Tamaño de página, de 1 a 1000 (100 por defecto) |

Cuando hay más claves, la respuesta incluye `next`: envíalo como `start` para obtener la página siguiente.

```bash
curl "https://kvnode.hola.cloud/v1/collections/sessions/keys?prefix=user:&limit=2" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{
  "items": [
    {"key": "user:1", "value": {"cart": 3}, "version": 4, "updated_at": 1797760800},
    {"key": "user:2", "value": {"cart": 0}, "version": 1, "updated_at": 1797760805}
  ],
  "next": "user:3"
}
```

## Versiones y peticiones condicionales

Cada escritura y cada borrado devuelve la nueva `version` de la clave, también como cabecera `ETag` (`"4"`). Las lecturas devuelven la versión actual en el cuerpo y en `ETag`.

| Cabecera | En | Efecto |
|---|---|---|
| `If-Match: "4"` | escritura, borrado | Solo se aplica si la clave está en la versión 4; si no, `412 version_conflict` |
| `If-None-Match: *` | escritura | Crea la clave solo si no existe; si no, `412 version_conflict` |
| `If-None-Match: "4"` | lectura | `304 Not Modified` si la clave sigue en la versión 4 |
| `Idempotency-Key: <id>` | escritura, borrado | Si la última escritura de la clave llevaba el mismo id y el mismo cuerpo, KVNode devuelve su resultado en lugar de escribir de nuevo (reintentos seguros); el mismo id con otro cuerpo recibe `409 idempotency_conflict` |

Ejemplo: actualizar una clave solo si nadie la ha cambiado desde que la leíste:

```bash
curl -X POST "https://kvnode.hola.cloud/v1/collections/sessions/keys/user:1" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -H 'If-Match: "4"' \
  -d '{"value": {"cart": 4}}'
```

`seq` en las respuestas de escritura es la posición de la escritura en el log de la colección; solo sirve para comparar escrituras de la misma colección.
