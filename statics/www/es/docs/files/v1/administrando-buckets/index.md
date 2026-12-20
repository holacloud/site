# Administrando buckets

Un bucket agrupa archivos y pertenece al proyecto de la credencial que lo crea. Los buckets se pueden crear, listar, leer y borrar; todavía no se pueden renombrar (`PATCH /v1/buckets/{bucket_id}` está registrado pero no hace nada).

## Crea un bucket

```bash
curl -X POST "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "assets", "description": "Static assets of my app"}'
```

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

- `name` es opcional y se recortan sus espacios: letras, dígitos, `_` y `-`, hasta 64 caracteres. Sin nombre, se usa el `id` del bucket como nombre.
- `description` es opcional, hasta 4096 caracteres.
- Un `name` o una `description` no válidos se rechazan (hoy con estado `500` y el motivo en `error.message`).
- Crear requiere el rol owner en el proyecto (`403 forbidden`); una credencial sin proyecto recibe `403 project_required`.

## Lista los buckets

Devuelve los buckets del proyecto del llamante; `created_h` es `created_timestamp` como fecha.

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
[
  {
    "created_h": "2026-06-21T12:40:00Z",
    "created_timestamp": 1782045600000000000,
    "description": "Static assets of my app",
    "id": "bucket-550e8400-e29b-41d4-a716-446655440000",
    "name": "assets",
    "owners": ["user-123"],
    "project_id": "project-123"
  }
]
```

## Obtén un bucket

```bash
curl "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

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

Un bucket que no existe, o que pertenece a otro proyecto, responde `404`.

## Borra un bucket

```bash
curl -X DELETE "https://files.hola.cloud/v1/buckets/bucket-550e8400-e29b-41d4-a716-446655440000" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

La respuesta es el bucket borrado. Solo se borra el bucket: sus archivos no, y dejan de ser accesibles. Borra antes los archivos.

## Publica un bucket como web

Un bucket se puede servir como web en un host del proyecto (tu subdominio gratuito o tu propio dominio) con un router `static`, que también admite aplicaciones de una sola página. Glue lee el bucket con una identidad de solo lectura, así que la web nunca puede modificarlo. Consulta [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/).
