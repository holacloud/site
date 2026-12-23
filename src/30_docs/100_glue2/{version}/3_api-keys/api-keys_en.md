<h1>Managing API Keys</h1>

Project API keys are the primary method for machine-to-machine authentication with HolaCloud services. Each key consists of a public identifier (Api-Key) and a secret (Api-Secret). The secret is stored hashed and cannot be retrieved after creation. Every key belongs to exactly one project and works with every platform service.

## Creating an API Key

### Through the Console

1. Log in to [https://console.hola.cloud](https://console.hola.cloud).
2. Open the project and go to **API keys**.
3. Click **Create API Key**.
4. Copy the Api-Key and Api-Secret immediately — the secret is shown only once.

### Through the Projects API

API keys are managed by the Projects API at `projects.hola.cloud`, with a console session (API keys cannot manage API keys: `403 ApiKeyNotAllowed`). The scopes must name exactly one project, one you own:

```bash
curl -X POST "https://projects.hola.cloud/v0/apikeys" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "CI/CD Key",
    "scopes": [
      {
        "projects": ["project-123"],
        "host_rules": {"*": "{}"}
      }
    ]
  }'
```

Expected response:

```json
{
  "id": "apikey-...",
  "name": "CI/CD Key",
  "key": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "secret": "f0e1d2c3-b4a5-6789-0fed-cba987654321",
  "secret_id": "apisecret-...",
  "secrets": [...],
  "owner_id": "user-1234",
  "scopes": [{"projects": ["project-123"], "host_rules": {"*": "{}"}}],
  "create_timestamp": 1766224800000000000
}
```

| Error | Cause |
|---|---|
| `400 ProjectRequired` | The scopes do not name exactly one project |
| `403 Forbidden` | The project does not belong to the authenticated user |

## Using an API Key

Send the Api-Key and Api-Secret headers to any platform host:

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

The `hola` CLI reads them from `HOLA_API_KEY` and `HOLA_API_SECRET`, or gets one with `hola login`, which you approve in the browser. It is named `hola CLI · <host>`.

## Listing API Keys

```bash
curl "https://projects.hola.cloud/v0/apikeys" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

The response is the list of your keys. Secrets are never returned in listings — they are only shown once, at creation.

## Rotating a Secret

A key can have several secrets, so you can rotate without downtime:

```bash
# Step 1: Create a new secret for the key
curl -X POST "https://projects.hola.cloud/v0/apikeys/APIKEY_ID/secrets" \
  -H "Cookie: YOUR_SESSION_COOKIE"

# Step 2: Update your applications with the new Api-Secret

# Step 3: Delete the old secret
curl -X DELETE "https://projects.hola.cloud/v0/apikeys/APIKEY_ID/secrets/OLD_SECRET_ID" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

A secret that was never used can be deleted at any time. A used secret can only be deleted once a newer secret has been used, so you cannot lock out an application that has not moved to the new secret yet.

## Revoking an API Key

```bash
curl -X DELETE "https://projects.hola.cloud/v0/apikeys/APIKEY_ID" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

The key and all its secrets are deleted. Any subsequent requests using it will receive `401 Unauthorized`.

## How Services Validate Keys

Backend services do not validate API keys. Glue2 does it, once per request:

1. Glue2 reads the `Api-Key` and `Api-Secret` headers (or the HTTP Basic credentials for the Run registry).
2. It looks up the key and compares the secret with the stored hash.
3. It resolves the key's project.
4. It forwards the request with a signed `X-Hola-Identity` (kind `apikey`, the key's project).
5. If the credentials are invalid, it returns `401 Unauthorized`.

The service verifies the signed identity and acts on its project. See [Projects, API keys and identity](/docs/platform/identity/).

## Security Recommendations

- **Treat Api-Secret like a password**: Never log it, commit it to version control, or share it in insecure channels.
- **One key per application and environment**: revoking one does not break the others.
- **Rotate secrets regularly**: create a new secret, move your applications to it, then delete the old one.
- **Audit keys regularly**: Delete unused keys to reduce the attack surface.
