# Borrar Lambda

`DELETE /api/v0/lambdas/{lambda_id}` borra una lambda de forma permanente. Su ruta deja de servirse al momento.

Requiere el rol owner en el proyecto de la lambda. Consulta [Autenticación](../).

## Parámetros de Ruta

| Parámetro | Tipo | Descripción |
|-----------|------|-------------|
| `lambda_id` | string | Identificador de la lambda |

## Ejemplo

```bash
curl -X DELETE "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

`200` con la lambda borrada (el mismo objeto que [Obtener Lambda](../get-lambda/)).

## Errores

| Estado | Cuerpo | Causa |
|--------|--------|-------|
| 401 | `{"error": {"code": "unauthenticated", ...}}` | Sin credenciales |
| 403 | `{"error": {"code": "forbidden", ...}}` | La lambda pertenece a otro proyecto, o falta el rol owner |
| 404 | `{"error": "Lambda '<id>' not found"}` | No hay ninguna lambda con ese id |
| 502 | `{"error": "Could not delete the lambda"}` | No se pudo borrar la lambda de la base de datos |
