# Borrar documentos

`POST /v1/databases/{databaseId}/collections/{collection}:remove` · API key

Petición: JSON, `Content-Type: application/json` · Respuesta: JSONL, o `204 No Content` con el cuerpo vacío

| Campo del cuerpo | Por defecto | Significado |
|---|---|---|
| `filter` | `{}` | Qué documentos; misma sintaxis que `:find`. |
| `limit` | `1` | Número máximo de documentos a borrar. `-1` borra todos los que coinciden. |

De varias peticiones simultáneas que borran el mismo documento, solo una lo recibe.

```bash
curl -X POST "https://inceptiondb.hola.cloud/v1/databases/$INCEPTIONDB_DATABASE/collections/customers:remove" \
  -H "Api-Key: $INCEPTIONDB_API_KEY" \
  -H "Api-Secret: $INCEPTIONDB_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"filter": {"id": "alan"}}'
```

Respuesta `200 OK`, los documentos borrados como JSON Lines:

```jsonl
{"id":"alan","name":"Alan Turing","plan":"free","mrr":0}
```
