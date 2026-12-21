# List collections

`GET /v1/collections`

Returns the names of the project's collections, in alphabetical order. Requires a project credential (see [Authentication](/docs/kvnode/v1/api-reference/)).

## Example

```bash
curl "https://kvnode.hola.cloud/v1/collections" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Response `200 OK`:

```json
{"collections": ["sessions", "settings"]}
```

Only the project's collections are listed, with their short names.
