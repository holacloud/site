# Listar Lambdas

`GET /api/v0/lambdas` lista las lambdas del proyecto del llamante, sin su código. No hay paginación.

Una sesión sin `X-Project` recibe las lambdas del llamante creadas antes de los proyectos (deprecado). Consulta [Autenticación](../).

## Ejemplo

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

```json
[
  {"id": "6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b", "name": "hello", "method": "GET", "path": "/api/hello"},
  {"id": "0d9e8f7a-6b5c-4d3e-2f1a-0b9c8d7e6f5a", "name": "calc", "method": "POST", "path": "/api/calc"}
]
```

Usa [Obtener Lambda](../get-lambda/) para ver el código y los demás campos.

## Errores

| Estado | Código | Causa |
|--------|--------|-------|
| 401 | `unauthenticated` | Sin credenciales |
| 403 | `project_required` | Una API key o un workload sin proyecto |
