# Console API Reference

The Console is a web application served at `https://console.hola.cloud`. It has no API of its own for your resources: the interface calls the public APIs of each service (`projects.hola.cloud`, `inceptiondb.hola.cloud`, `lambda.hola.cloud`, `files.hola.cloud`...) with your session and the `X-Project` header.

## Authentication

The endpoints below are public and need no credentials. To work with your resources from a script, call the services with a project API key: see [Projects, API keys and identity](/docs/platform/identity/).

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/version` | [Version of the Console](/docs/console/v1/api-reference/get-version/) |
| `GET` | `/fakeapi/...` | [Fixed demo data for local development](/docs/console/v1/api-reference/fake-api/) |
