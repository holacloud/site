# Listar Loggers

`GET /v1/loggers` devuelve los loggers del proyecto del llamante: primero el logger del proyecto (se crea si no existe) y después los demás por nombre.

```bash
curl "https://instantlogs.hola.cloud/v1/loggers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

Un array de loggers, con los campos de [Obtener Logger](/es/docs/logs/v1/api-reference/get-logger/):

```json
[
  {
    "id": "logger-project-project-123",
    "name": "Project logs: project-123",
    "kind": "project",
    "project_id": "project-123",
    "...": "..."
  },
  {
    "id": "logger-5f0c2b9e-8f3a-4c41-9d0e-2a7b6c1d3e4f",
    "name": "app",
    "kind": "manual",
    "project_id": "project-123",
    "...": "..."
  }
]
```

Una sesión sin `X-Project` recibe los loggers creados antes de que existieran los proyectos de los que el usuario es owner.
