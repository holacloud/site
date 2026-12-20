# Borrar colección

`DELETE /v1/collections/{collection}`

Borra una colección del proyecto con todas sus claves. No se puede deshacer. Requiere el rol owner (consulta [Autenticación](/es/docs/kvnode/v1/api-reference/)).

## Ejemplo

```bash
curl -X DELETE "https://kvnode.hola.cloud/v1/collections/sessions" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Respuesta `200 OK`:

```json
{"ok": true, "collection": "sessions"}
```

## Errores

| Estado | Código | Significado |
|--------|--------|-------------|
| 400 | `invalid_collection` | Nombre no válido o demasiado largo |
| 409 | `collection_busy` | Todavía hay escrituras pendientes en la colección; reintenta |
