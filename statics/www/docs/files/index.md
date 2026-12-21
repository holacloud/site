# Files

Files stores files in **buckets**. A bucket belongs to a project, and each file is addressed by its name inside the bucket, a path such as `img/logo.png`. The API is at `https://files.hola.cloud`; a bucket can also be published as a website on your own host.

## Authentication

Every `/v1` endpoint needs a credential of the project, which Glue verifies before forwarding the request: a project API key, a console session with `X-Project: <project-id>`, or the workload credential of a lambda or a container.

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

- Buckets belong to the project of the credential that creates them (`project_id`). Files belong to the project of their bucket.
- Any identity of the project can read buckets and files. Creating buckets, uploading and deleting needs the owner role (today every member and every project API key is an owner); otherwise `403 forbidden`.
- Buckets of other projects answer `404`. A credential without a project gets `403 project_required`.
- Buckets created before projects stay available to the users in their `owners`, with a session and without `X-Project`.

See [Projects, API keys and identity](/docs/platform/identity/).

## Uploads, downloads and websites

- A file is uploaded with `PUT` and the raw content as the body. Uploading a name that already exists replaces its contents.
- The stored `mime_type` is chosen by extension (`.html`, `.js`, `.css`, `.svg`, `.json`, `.wasm`...), then by the `Content-Type` sent by the client, then by the first bytes.
- `GET` and `HEAD` of a file answer with `Content-Type`, `Content-Length`, `ETag` and `Last-Modified`, and support `If-None-Match`/`If-Modified-Since` (`304`) and `Range` (`206`).
- Downloads from `files.hola.cloud` carry `Content-Security-Policy: sandbox`: an uploaded HTML page cannot run scripts there. To publish a website from a bucket, serve it on your own host with a `static` router. See [Routing and static sites](/docs/platform/routing/).

## Data model

Bucket: `id`, `project_id`, `created_timestamp`, `owners`, `name`, `description`.

File: `id`, `uuid`, `project_id`, `created_timestamp`, `updated_timestamp`, `owners`, `status`, `size`, `name`, `bucket`, `hash_md5`, `hash_sha256`, `mime_type`.

Timestamps are Unix nanoseconds. `owners` holds the user behind the credential that created the resource (for an API key, the user who created the key).

## API

| Method | Path | Description |
|--------|------|-------------|
| GET | `/v1/buckets` | List the buckets of the project |
| POST | `/v1/buckets` | Create a bucket |
| GET | `/v1/buckets/{bucket_id}` | Get a bucket |
| DELETE | `/v1/buckets/{bucket_id}` | Delete a bucket |
| GET | `/v1/buckets/{bucket_id}/list/{prefix}` | List the files whose name starts with `prefix` |
| PUT | `/v1/buckets/{bucket_id}/files/{name}` | Upload or replace a file |
| GET | `/v1/buckets/{bucket_id}/files/{name}` | Download a file, or its JSON with `?metadata` |
| HEAD | `/v1/buckets/{bucket_id}/files/{name}` | The headers of a download, without body |
| DELETE | `/v1/buckets/{bucket_id}/files/{name}` | Delete a file |
| GET | `/version`, `/openapi.json` | Service version and OpenAPI spec, without credentials |

`PATCH /v1/buckets/{bucket_id}` is registered but does nothing: buckets cannot be renamed yet.

Start with [Getting started](/docs/files/v1/getting-started/) or go to the [API reference](/docs/files/v1/api-reference/).
