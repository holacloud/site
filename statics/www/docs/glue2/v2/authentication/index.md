<h1>Authentication</h1>

Glue2 authenticates every request once, before it reaches any service. It supports three kinds of credentials: **project API keys**, **sessions** and **workload credentials**. The result is a signed identity that the services verify; they never see the credentials themselves.

## Project API Keys

API keys provide machine-to-machine authentication. Each key is a two-part credential consisting of an **Api-Key** (public identifier) and an **Api-Secret** (private secret). The secret is stored hashed and cannot be retrieved after creation.

Every API key belongs to exactly one project and acts only on it. The same key works with every platform service:

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

The Run registry accepts the same key as HTTP Basic credentials (`docker login run.hola.cloud -u <api key> -p <api secret>`).

On the Projects API, an API key can only read its own project and replace its routers; every other operation needs a session (`403 ApiKeyNotAllowed`).

## Sessions

Session-based authentication is used by browser users of the HolaCloud Console. Users log in with Google or GitHub through `auth.hola.cloud`, and the session is kept in an HTTP-only, Secure cookie for the HolaCloud subdomains.

A user can be an owner of several projects, so a request made with a session chooses its project with the `X-Project: <project-id>` header. Glue2 checks that the user is a member of the project; a request with several `X-Project` headers is refused with `400`. Without `X-Project` the request has no project, and services that need one answer `403 project_required`.

## Workload Credentials

Code running on HolaCloud (lambdas and Run containers) receives short-lived credentials of its own project and sends them as a bearer token:

```http
Authorization: Bearer holawl1....
```

They are valid for 15 minutes by default, act only on their own project, and are never forwarded to the backend. An invalid or expired credential gets `401`, and a credential sent any other way (without the `Bearer` scheme, as a password, in `Api-Key`/`Api-Secret`) is refused with `401`. See [Workload identity](/docs/platform/workload-identity/).

## Optional vs Required Auth

Glue2 resolves the credential and forwards the request; each service decides what needs authentication:

- Anonymous requests pass through without identity. Services answer `401 unauthenticated` on the endpoints that need one.
- Requests with an invalid credential are rejected with `401`.
- On the hosts of a project, API keys and workload credentials are taken only when API keys are enabled in the project.

## The Signed Identity

After authenticating, Glue2 removes the identity headers sent by the client and adds `X-Hola-Identity`: an Ed25519-signed token, valid for 60 seconds and only for the host the request was addressed to, with the project, the kind of caller (`user`, `apikey`, `workload`, `service`), the user and a request id. Services verify it with Glue2's public keys and trust nothing else. See [Projects, API keys and identity](/docs/platform/identity/).

Errors use the same JSON shape in every service:

```json
{"error": {"code": "unauthenticated", "message": "...", "hint": "...", "docs_url": "..."}}
```

## Auth Flow Summary

```
Method        Credentials                    Typical Use            Scope
──────────────────────────────────────────────────────────────────────────────
API Key       Api-Key + Api-Secret           Scripts, CI, hola CLI  One project
Session       Cookie (http-only) + X-Project Browser users          The user's projects
Workload      Authorization: Bearer holawl1  Lambdas, containers    Their own project
```

## Managing API Keys Through the Console

API keys are managed in the HolaCloud Console, in **project > API keys**. From there you can:

- Create new key pairs (Api-Key + Api-Secret)
- View existing keys (the secret is shown once, at creation)
- Revoke keys

## Security Best Practices

- **One project per environment**: staging and production are separate projects with separate keys, so a staging key can never touch production.
- **Rotate keys regularly**: Generate new secrets and update your applications periodically.
- **Prefer workload credentials**: Code running on HolaCloud should use `hola.fetch` or `HOLA_TOKEN_URL` instead of API keys.
- **HTTPS only**: Always use `https://` — never send credentials over plain HTTP.
- **Store secrets securely**: Use environment variables or a secrets manager. Never hardcode secrets in source code.
- **Revoke compromised keys immediately**: Use the Console or API to revoke keys if they are exposed.

## Next Steps

- Learn how to create and manage API keys in [Managing API Keys](/docs/glue2/v1/api-keys/).
- Review architecture and routing in [Architecture & Routing](/docs/glue2/v1/architecture-routing/).
