# Files

HolaCloud Files provides a REST API for storing files in buckets. Buckets group files, and each file is addressed by its path after `/files/` or filtered by prefix after `/list/`.

## Authentication

Requests come through Glue, which verifies the credential and forwards a signed identity. Use a project API key on every `/v1` endpoint:

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Buckets belong to the project of the caller (`project_id`), and files belong to the project of their bucket. Every member of the project can read them, and owners can modify them. Buckets created before projects stay available to the users in their `owners`, with a session. See [Projects, API keys and identity](/docs/platform/identity/).

## Uploads, Downloads and Websites

- Uploading a file with the name of an existing one replaces its contents.
- The stored `mime_type` is chosen by extension (`.html`, `.js`, `.css`, `.svg`, `.json`, `.wasm`...), then by the `Content-Type` sent by the client, then by the first bytes.
- `GET` and `HEAD` of a file answer with `Content-Type`, `Content-Length`, `ETag` and `Last-Modified`, and support `If-None-Match`/`If-Modified-Since` (`304`) and `Range` (`206`).
- Downloads from `files.hola.cloud` carry `Content-Security-Policy: sandbox`: an uploaded HTML page cannot run scripts there. To publish a website from a bucket, serve it on your own host with a Glue `static` router. See [Routing and static sites](/docs/platform/routing/).

## Data Model

Bucket objects use these fields: `id`, `project_id`, `created_timestamp`, `owners`, `name`, and `description`.

File objects use these fields: `id`, `uuid`, `created_timestamp`, `updated_timestamp`, `owners`, `status`, `size`, `name`, `bucket`, `hash_md5`, `hash_sha256`, and `mime_type`.

## API Reference

All endpoints are under the base URL `https://files.hola.cloud`.

| Method | Path | Description |
|--------|------|-------------|
| GET | `/v1/buckets` | List the buckets of the caller's project |
| POST | `/v1/buckets` | Create a bucket |
| GET | `/v1/buckets/{bucket_id}` | Get bucket details |
| PATCH | `/v1/buckets/{bucket_id}` | Not implemented |
| DELETE | `/v1/buckets/{bucket_id}` | Delete a bucket |
| GET | `/v1/buckets/{bucket_id}/list/*` | List files in a bucket, optionally filtering by prefix |
| PUT | `/v1/buckets/{bucket_id}/files/*` | Upload a file |
| GET | `/v1/buckets/{bucket_id}/files/*` | Download a file, or return JSON metadata with `?metadata` |
| DELETE | `/v1/buckets/{bucket_id}/files/*` | Delete a file |
| HEAD | `/v1/buckets/{bucket_id}/files/*` | Return file headers |
