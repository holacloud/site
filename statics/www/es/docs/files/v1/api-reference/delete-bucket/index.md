# Borrar bucket

`DELETE /v1/buckets/{bucket_id}` borra un bucket. Sus archivos no se borran y dejan de ser accesibles: bórralos antes.

## Autenticación

Owner del proyecto. Consulta [Autenticación](/es/docs/files/v1/api-reference/).

## Parámetros de ruta

| Parámetro | Descripción |
|-----------|-------------|
| `bucket_id` | Id del bucket |

## Petición

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

El bucket borrado:

```json
{
  "id": "bucket-550e8400-e29b-41d4-a716-446655440000",
  "project_id": "project-123",
  "created_timestamp": 1782045600000000000,
  "owners": ["user-123"],
  "name": "assets",
  "description": "Static assets of my app"
}
```

## Errores

| Estado | Descripción |
|--------|-------------|
| 401 | `unauthenticated`: sin credencial válida |
| 403 | `forbidden`: no es owner del proyecto |
| 404 | `NotFound`: el bucket no existe o pertenece a otro proyecto |
| 500 | Error de almacenamiento |
