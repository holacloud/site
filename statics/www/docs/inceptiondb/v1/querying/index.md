# Querying

`:find` returns the documents that match a filter, as JSON Lines (JSONL): one document per line.

**Before you start:** this guide reads the `customers` collection as [Getting started](/docs/inceptiondb/v2/getting-started/) leaves it, with Ada and Grace, and uses its environment variables. It does not change any data.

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

The body of the request:

| Field | Default | Meaning |
|---|---|---|
| `filter` | `{}` (everything) | Conditions the documents must meet. |
| `limit` | `1` | How many documents to return. `-1` returns all of them. |
| `skip` | `0` | How many matching documents to skip first, for pagination. |
| `index` | none | Answer the query with an [index](/docs/inceptiondb/v2/indexes/). |

> **Always send a `limit`.** Without it, `:find` returns **one** document and `:patch` and `:remove` change only one, even when more match.

When nothing matches, the answer is `204 No Content` with an empty body.

## Filters

A filter is a JSON object. Each field is a condition and all of them must be met.

**Equal to a value**: `{"plan": "pro", "country": "GB"}`.

**Compare** with an operator:

```bash
curl -X POST "https://inceptiondb.hola.cloud/v1/databases/$INCEPTIONDB_DATABASE/collections/customers:find" \
  -H "Api-Key: $INCEPTIONDB_API_KEY" \
  -H "Api-Secret: $INCEPTIONDB_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"filter": {"mrr": {"$ge": 100, "$lt": 500}}, "limit": 10}'
```

| Operator | Matches when the field | Example |
|---|---|---|
| `$eq` | is equal to the value | `{"plan": {"$eq": "pro"}}` |
| `$ne` | is not equal | `{"plan": {"$ne": "free"}}` |
| `$gt` | is greater than | `{"mrr": {"$gt": 100}}` |
| `$gte`, `$ge` | is greater than or equal | `{"mrr": {"$ge": 100}}` |
| `$lt` | is less than | `{"mrr": {"$lt": 100}}` |
| `$lte`, `$le` | is less than or equal | `{"mrr": {"$le": 100}}` |
| `$in` | is one of the values | `{"plan": {"$in": ["pro", "team"]}}` |
| `$nin` | is none of the values | `{"country": {"$nin": ["US", "GB"]}}` |
| `$contains` | is a text that contains the value | `{"email": {"$contains": "@example.com"}}` |

> **An operator that does not exist is an error.** The answer is `400` `invalid_filter` with the list of valid operators, also in `:patch` and `:remove`. `$gte` and `$ge` are the same operator, and so are `$lte` and `$le`.

Dates written as text in ISO format (`"2026-10-28T09:30:00Z"`) compare in time order: `{"created_at": {"$gt": "2026-01-01"}}`.

## Combine conditions

Several fields must all match. To match **any** of several conditions, use `$or`:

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

`$and` takes a list too, and is useful to apply two conditions to the same field.

## Nested fields

Reach a field inside an object with a dot:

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

A condition on an array field matches when **any element** meets it. The customers tagged `vip`:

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

## Pagination

Combine `skip` and `limit`. The second page of 25 documents:

```bash
curl -X POST "https://inceptiondb.hola.cloud/v1/databases/$INCEPTIONDB_DATABASE/collections/customers:find" \
  -H "Api-Key: $INCEPTIONDB_API_KEY" \
  -H "Api-Secret: $INCEPTIONDB_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"filter": {}, "skip": 25, "limit": 25}'
```

Without an index, documents come in no particular order. To get them sorted, or to make queries on large collections fast, use an [index](/docs/inceptiondb/v2/indexes/).

## Count

`:count` takes the same body as `:find` and answers only how many documents match, without a limit unless you set one. With `group_by`, the name of a top level field, it also counts each of its values:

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

Groups come with the most frequent first. Documents without the field count as `null`. More than 10,000 different values is an error (`400`). When nothing matches, the answer is `200` with `{"count":0}`.

## A query answers 204 when you expected documents

`204 No Content` means that no document matched. It has an empty body: check the status code before decoding anything. The usual causes:

- **A field name with another spelling.** Names are case-sensitive: `Country` is not `country`.
- **A value of another type.** `{"mrr": "120"}` looks for the text `"120"`, not the number `120`.
- **`skip` beyond the last match**, like the second page of a collection with fewer documents than one page.

## Try it in the console

The [console](https://inceptiondb.hola.cloud/) runs your filter while you type, suggests the field names of your data and shows example filters made from it. The **Schema** tab lists every field with its type and most common values.
