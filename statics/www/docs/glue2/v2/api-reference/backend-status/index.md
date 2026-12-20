# Backend Status

Requests `https://<host>` for the first host of the first router of every project, with a 3 second timeout, and returns what each one answered.

## Authentication

Platform admins only: the console session of a user listed in Glue2's admin configuration. Requests without credentials get `401`; API keys and users who are not admins get `403`.

## Request

```http
GET /v0/status
Host: glue2.hola.cloud
```

```bash
curl "https://glue2.hola.cloud/v0/status" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## Response

```json
[
  {
    "id": "project-123",
    "name": "My Project",
    "host": "my-project.hola.cloud",
    "status": 200,
    "statusText": "200 OK"
  },
  {
    "id": "project-456",
    "name": "Another Project",
    "host": "another-project.hola.cloud",
    "error": "Get \"https://another-project.hola.cloud\": context deadline exceeded (Client.Timeout exceeded while awaiting headers)"
  }
]
```

When the request fails, the item has `error` instead of `status` and `statusText`.
