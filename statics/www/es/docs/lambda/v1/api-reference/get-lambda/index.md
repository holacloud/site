# Obtener Lambda

`GET /api/v0/lambdas/{lambda_id}` devuelve una lambda, con su código.

Cualquier identidad del proyecto de la lambda puede leerla. Consulta [Autenticación](../).

## Parámetros de Ruta

| Parámetro | Tipo | Descripción |
|-----------|------|-------------|
| `lambda_id` | string | Identificador de la lambda |

## Ejemplo

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

```json
{
  "id": "6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b",
  "created_timestamp": 1766223000123456789,
  "owner": "user-123",
  "project_id": "project-123",
  "name": "hello",
  "language": "javascript",
  "code": "write(\"Hello, \" + (query(\"name\") || \"world\"));",
  "method": "GET",
  "path": "/api/hello"
}
```

## Errores

| Estado | Cuerpo | Causa |
|--------|--------|-------|
| 401 | `{"error": {"code": "unauthenticated", ...}}` | Sin credenciales |
| 403 | `{"error": {"code": "forbidden", ...}}` | La lambda pertenece a otro proyecto |
| 404 | `{"error": "Lambda '<id>' not found"}` | No hay ninguna lambda con ese id |
