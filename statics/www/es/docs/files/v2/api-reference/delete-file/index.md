# Borrar archivo

`DELETE /v1/buckets/{bucket_id}/files/{name}` borra un archivo y su contenido.

## Autenticación

Owner del proyecto. Consulta [Autenticación](/es/docs/files/v1/api-reference/).

## Parámetros de ruta

| Parámetro | Descripción |
|-----------|-------------|
| `bucket_id` | Id del bucket |
| `name` | Nombre del archivo, el resto de la ruta; puede contener `/` |

## Petición

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000/files/img/logo.png" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

`200` con el cuerpo vacío.

## Errores

| Estado | Descripción |
|--------|-------------|
| 401 | `unauthenticated`: sin credencial válida |
| 403 | `forbidden`: no es owner del proyecto |
| 404 | `NotFound`: el bucket no existe o pertenece a otro proyecto |
| 404 | `FileNotFound`: el archivo no existe |
| 500 | Error de almacenamiento |
