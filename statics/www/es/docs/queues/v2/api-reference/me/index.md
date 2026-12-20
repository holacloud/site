# Me

`GET /me` devuelve la identidad que el servicio recibió de Glue para la petición. Requiere credenciales pero no un proyecto.

```bash
curl "https://queues.hola.cloud/me" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

Con una API key del proyecto:

```json
{
  "kind": "apikey",
  "subject": "apikey:ak-123",
  "project_id": "project-123",
  "roles": ["owner"],
  "api_key": {
    "id": "ak-123",
    "name": "ci",
    "owner_id": "user-123"
  }
}
```

| Campo | Descripción |
|-------|-------------|
| `kind` | `user`, `apikey`, `workload` o `service` |
| `subject` | Id estable del llamante |
| `project_id` | El proyecto sobre el que actúa la petición (no aparece en una sesión sin `X-Project`) |
| `roles` | `owner` cuando hay proyecto |
| `user` | En sesiones: `id`, `nick`, `email`, `picture` |
| `api_key` | En API keys: `id`, `name`, `owner_id` (el usuario que la creó) |

Sin credenciales la respuesta es `401 unauthenticated`.
