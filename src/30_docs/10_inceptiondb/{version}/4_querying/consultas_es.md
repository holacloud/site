# Consultas

`:find` devuelve los documentos que cumplen un filtro, como JSON Lines (JSONL): un documento por línea.

**Antes de empezar:** esta guía lee la colección `customers` tal como la deja [Primeros pasos](/es/docs/inceptiondb/v2/primeros-pasos/), con Ada y Grace, y usa sus variables de entorno. No cambia ningún dato.

```bash
curl -X POST "https://inceptiondb.hola.cloud/v1/databases/$INCEPTIONDB_DATABASE/collections/customers:find" \
  -H "Api-Key: $INCEPTIONDB_API_KEY" \
  -H "Api-Secret: $INCEPTIONDB_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"filter": {"plan": "pro"}, "limit": 10}'
```

```jsonl
{"id":"ada","name":"Ada Lovelace","email":"ada@example.com","plan":"pro","country":"GB","mrr":120,"tags":["vip","beta"],"address":{"city":"London","zip":"N1"}}
```

El cuerpo de la petición:

| Campo | Por defecto | Significado |
|---|---|---|
| `filter` | `{}` (todo) | Condiciones que deben cumplir los documentos. |
| `limit` | `1` | Cuántos documentos devolver. `-1` los devuelve todos. |
| `skip` | `0` | Cuántos documentos que coinciden saltar primero, para paginar. |
| `index` | ninguno | Responder la consulta con un [índice](/es/docs/inceptiondb/v2/indices/). |

> **Envía siempre un `limit`.** Sin él, `:find` devuelve **un** documento y `:patch` y `:remove` cambian solo uno, aunque coincidan más.

Cuando nada coincide, la respuesta es `204 No Content` con el cuerpo vacío.

## Filtros

Un filtro es un objeto JSON. Cada campo es una condición y deben cumplirse todas.

**Igual a un valor**: `{"plan": "pro", "country": "GB"}`.

**Comparar** con un operador:

```bash
curl -X POST "https://inceptiondb.hola.cloud/v1/databases/$INCEPTIONDB_DATABASE/collections/customers:find" \
  -H "Api-Key: $INCEPTIONDB_API_KEY" \
  -H "Api-Secret: $INCEPTIONDB_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"filter": {"mrr": {"$ge": 100, "$lt": 500}}, "limit": 10}'
```

| Operador | Coincide cuando el campo | Ejemplo |
|---|---|---|
| `$eq` | es igual al valor | `{"plan": {"$eq": "pro"}}` |
| `$ne` | no es igual | `{"plan": {"$ne": "free"}}` |
| `$gt` | es mayor que | `{"mrr": {"$gt": 100}}` |
| `$gte`, `$ge` | es mayor o igual que | `{"mrr": {"$ge": 100}}` |
| `$lt` | es menor que | `{"mrr": {"$lt": 100}}` |
| `$lte`, `$le` | es menor o igual que | `{"mrr": {"$le": 100}}` |
| `$in` | es uno de los valores | `{"plan": {"$in": ["pro", "team"]}}` |
| `$nin` | no es ninguno de los valores | `{"country": {"$nin": ["US", "GB"]}}` |
| `$contains` | es un texto que contiene el valor | `{"email": {"$contains": "@example.com"}}` |

> **Un operador que no existe es un error.** La respuesta es `400` `invalid_filter` con la lista de operadores válidos, también en `:patch` y `:remove`. `$gte` y `$ge` son el mismo operador, igual que `$lte` y `$le`.

Las fechas escritas como texto en formato ISO (`"2026-10-28T09:30:00Z"`) se comparan en orden cronológico: `{"created_at": {"$gt": "2026-01-01"}}`.

## Combinar condiciones

Varios campos deben cumplirse todos. Para que coincida **cualquiera** de varias condiciones, usa `$or`:

```bash
curl -X POST "https://inceptiondb.hola.cloud/v1/databases/$INCEPTIONDB_DATABASE/collections/customers:find" \
  -H "Api-Key: $INCEPTIONDB_API_KEY" \
  -H "Api-Secret: $INCEPTIONDB_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"filter": {"$or": [{"plan": "team"}, {"country": "US"}]}, "limit": 10}'
```

```jsonl
{"id":"grace","name":"Grace Hopper","email":"grace@example.com","plan":"team","country":"US","mrr":480,"tags":["vip"],"address":{"city":"New York","zip":"10001"}}
```

`$and` también recibe una lista, y sirve para aplicar dos condiciones al mismo campo.

## Campos anidados

Llega a un campo dentro de un objeto con un punto:

```bash
curl -X POST "https://inceptiondb.hola.cloud/v1/databases/$INCEPTIONDB_DATABASE/collections/customers:find" \
  -H "Api-Key: $INCEPTIONDB_API_KEY" \
  -H "Api-Secret: $INCEPTIONDB_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"filter": {"address.city": "London"}, "limit": 10}'
```

```jsonl
{"id":"ada","name":"Ada Lovelace","email":"ada@example.com","plan":"pro","country":"GB","mrr":120,"tags":["vip","beta"],"address":{"city":"London","zip":"N1"}}
```

## Arrays

Una condición sobre un campo que es un array se cumple cuando **cualquiera de sus elementos** la cumple. Los clientes con la etiqueta `vip`:

```bash
curl -X POST "https://inceptiondb.hola.cloud/v1/databases/$INCEPTIONDB_DATABASE/collections/customers:find" \
  -H "Api-Key: $INCEPTIONDB_API_KEY" \
  -H "Api-Secret: $INCEPTIONDB_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"filter": {"tags": "vip"}, "limit": 10}'
```

```jsonl
{"id":"ada","name":"Ada Lovelace","email":"ada@example.com","plan":"pro","country":"GB","mrr":120,"tags":["vip","beta"],"address":{"city":"London","zip":"N1"}}
{"id":"grace","name":"Grace Hopper","email":"grace@example.com","plan":"team","country":"US","mrr":480,"tags":["vip"],"address":{"city":"New York","zip":"10001"}}
```

## Paginación

Combina `skip` y `limit`. La segunda página de 25 documentos:

```bash
curl -X POST "https://inceptiondb.hola.cloud/v1/databases/$INCEPTIONDB_DATABASE/collections/customers:find" \
  -H "Api-Key: $INCEPTIONDB_API_KEY" \
  -H "Api-Secret: $INCEPTIONDB_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"filter": {}, "skip": 25, "limit": 25}'
```

Sin índice, los documentos no llegan en ningún orden concreto. Para recibirlos ordenados, o para que las consultas sobre colecciones grandes sean rápidas, usa un [índice](/es/docs/inceptiondb/v2/indices/).

## Contar

`:count` recibe el mismo cuerpo que `:find` y responde solo cuántos documentos coinciden, sin límite salvo que lo indiques. Con `group_by`, el nombre de un campo de primer nivel, cuenta también cada uno de sus valores:

```bash
curl -X POST "https://inceptiondb.hola.cloud/v1/databases/$INCEPTIONDB_DATABASE/collections/customers:count" \
  -H "Api-Key: $INCEPTIONDB_API_KEY" \
  -H "Api-Secret: $INCEPTIONDB_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"filter": {"tags": "vip"}, "group_by": "plan"}'
```

```json
{"count":2,"groups":[{"value":"pro","count":1},{"value":"team","count":1}]}
```

Los grupos vienen del más frecuente al menos. Los documentos sin el campo cuentan como `null`. Más de 10.000 valores distintos es un error (`400`). Si nada coincide, la respuesta es `200` con `{"count":0}`.

## Una consulta responde 204 cuando esperabas documentos

`204 No Content` significa que ningún documento coincide. Tiene el cuerpo vacío: comprueba el código de estado antes de decodificar nada. Las causas habituales:

- **Un nombre de campo escrito de otra forma.** Los nombres distinguen mayúsculas y minúsculas: `Country` no es `country`.
- **Un valor de otro tipo.** `{"mrr": "120"}` busca el texto `"120"`, no el número `120`.
- **Un `skip` más allá de la última coincidencia**, como la segunda página de una colección con menos documentos que una página.

## Pruébalo en la consola

La [consola](https://inceptiondb.hola.cloud/) ejecuta tu filtro mientras escribes, sugiere los nombres de campo de tus datos y muestra filtros de ejemplo sacados de ellos. La pestaña **Schema** lista cada campo con su tipo y sus valores más comunes.
