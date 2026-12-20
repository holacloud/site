# Crear Lambda

`POST /api/v0/lambdas` crea una lambda en el proyecto del llamante. Su ruta se sirve en los hosts del proyecto al momento.

Requiere el rol owner en el proyecto (las API keys del proyecto lo tienen). Consulta [Autenticación](../).

## Cuerpo de la Petición

| Campo | Tipo | Descripción |
|-------|------|-------------|
| `name` | string | Nombre de la lambda |
| `language` | string | `javascript` (por defecto: cualquier otro valor), `static-html`, `static-css` o `static-js` |
| `code` | string | Código JavaScript o contenido estático |
| `method` | string | Método HTTP de su ruta (`GET`, `POST`...), o `*` para cualquier método |
| `path` | string | Ruta HTTP, como `/api/items/{id}` |

Ningún campo es obligatorio, pero una lambda sin `method` o sin `path` no se sirve en los hosts del proyecto. El código no se comprueba aquí: una lambda `javascript` que no compila responde `500` en su ruta (`PATCH` sí lo comprueba).

## Ejemplo

```bash
curl -X POST "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "hello",
    "language": "javascript",
    "method": "GET",
    "path": "/api/hello",
    "code": "write(\"Hello, \" + (query(\"name\") || \"world\"));"
  }'
```

## Respuesta

`200` con la nueva lambda:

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

| Estado | Código | Causa |
|--------|--------|-------|
| 401 | `unauthenticated` | Sin credenciales |
| 403 | `project_required` | Una API key o un workload sin proyecto |
| 403 | `forbidden` | El llamante no tiene el rol owner en el proyecto |
