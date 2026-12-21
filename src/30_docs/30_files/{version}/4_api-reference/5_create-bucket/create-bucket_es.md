# Crear bucket

`POST /v1/buckets` crea un bucket en el proyecto del llamante.

## Autenticación

Owner del proyecto. Consulta [Autenticación](/es/docs/files/v1/api-reference/).

## Cuerpo de la petición

| Campo | Tipo | Descripción |
|-------|------|-------------|
| `name` | string | Opcional. Letras, dígitos, `_` y `-`, hasta 64 caracteres; se recortan los espacios. Sin nombre, se usa el `id`. |
| `description` | string | Opcional, hasta 4096 caracteres. |

Un `name` o una `description` no válidos se rechazan, hoy con estado `500`.

## Petición

```bash
curl -X POST "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "assets", "description": "Static assets of my app"}'
```

## Respuesta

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
| 403 | `project_required`: la credencial no tiene proyecto |
| 403 | `forbidden`: no es owner del proyecto |
| 500 | Error de almacenamiento |
