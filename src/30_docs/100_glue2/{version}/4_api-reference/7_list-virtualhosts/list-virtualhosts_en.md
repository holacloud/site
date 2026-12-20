# List Virtualhosts

Returns the hosts the gateway currently routes: the hosts of every project (subdomains and verified custom domains).

## Authentication

Platform admins only: the console session of a user listed in Glue2's admin configuration. Requests without credentials get `401`; API keys and users who are not admins get `403`.

## Request

```http
GET /v0/virtualhosts
Host: glue2.hola.cloud
```

```bash
curl "https://glue2.hola.cloud/v0/virtualhosts" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## Response

```json
["my-project.hola.cloud", "www.example.com"]
```
