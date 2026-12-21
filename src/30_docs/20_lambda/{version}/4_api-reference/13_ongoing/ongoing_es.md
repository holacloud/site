# Listar Invocaciones en Curso

`GET /ongoing` devuelve las invocaciones de las lambdas del proyecto que se están ejecutando en este momento, indexadas por un id de invocación. El código de las lambdas nunca se incluye.

Cualquier identidad del proyecto puede llamarlo. Consulta [Autenticación](../).

## Ejemplo

```bash
curl "https://lambda.hola.cloud/ongoing" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

```json
{
  "3c4d5e6f-7a8b-4c9d-8e0f-1a2b3c4d5e6f": {
    "Lambda": {
      "id": "6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b",
      "name": "hello",
      "project_id": "project-123",
      "method": "GET",
      "path": "/api/hello"
    },
    "Timestamp": "2026-12-20T10:30:00.123456789Z"
  }
}
```

`{}` cuando no se está ejecutando nada. `Timestamp` es el momento en que empezó la invocación.

## Errores

| Estado | Código | Causa |
|--------|--------|-------|
| 401 | `unauthenticated` | Sin credenciales |
