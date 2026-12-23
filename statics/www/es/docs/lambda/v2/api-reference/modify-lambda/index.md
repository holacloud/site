# Modificar Lambda

`PATCH /api/v0/lambdas/{lambda_id}` cambia los campos que envíes y deja los demás como están. La nueva ruta y el nuevo código se sirven al momento; un método o una ruta anteriores dejan de responder.

Requiere el rol owner en el proyecto de la lambda. Consulta [Autenticación](../).

## Parámetros de Ruta

| Parámetro | Tipo | Descripción |
|-----------|------|-------------|
| `lambda_id` | string | Identificador de la lambda |

## Cuerpo de la Petición

Todos los campos son opcionales.

| Campo | Tipo | Descripción |
|-------|------|-------------|
| `name` | string | Nombre de la lambda |
| `language` | string | `javascript` (cualquier otro valor), `static-html`, `static-css` o `static-js` |
| `code` | string | Código JavaScript o contenido estático. El JavaScript debe compilar |
| `method` | string | Método HTTP de su ruta, o `*` para cualquier método |
| `path` | string | Ruta HTTP |

## Ejemplo

```bash
curl -X PATCH "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"code": "write(\"Hello again\");"}'
```

## Respuesta

`200` con la lambda actualizada completa (el mismo objeto que [Obtener Lambda](../get-lambda/)).

## Errores

| Estado | Cuerpo | Causa |
|--------|--------|-------|
| 400 | `{"error": {"code": "lambda_compile_error", "message": "the code does not compile: SyntaxError: ...", ...}}` | `code` no compila; no se cambia nada |
| 401 | `{"error": {"code": "unauthenticated", ...}}` | Sin credenciales |
| 403 | `{"error": {"code": "forbidden", ...}}` | La lambda pertenece a otro proyecto, o falta el rol owner |
| 404 | `{"error": "Lambda '<id>' not found"}` | No hay ninguna lambda con ese id |
| 502 | `{"error": "Could not persist the lambda"}` | No se pudo leer o guardar la lambda |
