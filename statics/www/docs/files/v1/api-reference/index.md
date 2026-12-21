# Files API reference

Base URL: `https://files.hola.cloud`

## Authentication

Every `/v1` endpoint needs a credential of the project: the project API key headers (`Api-Key` and `Api-Secret`), a console session with `X-Project: <project-id>`, or a workload credential (`Authorization: Bearer holawl1...`). Reading needs any identity of the project; creating, uploading and deleting needs the owner role. See [Projects, API keys and identity](/docs/platform/identity/).

```bash
curl "https://files.hola.cloud/v1/buckets" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/v1/buckets` | [List buckets](/docs/files/v1/api-reference/list-buckets/) |
| POST | `/v1/buckets` | [Create a bucket](/docs/files/v1/api-reference/create-bucket/) |
| GET | `/v1/buckets/{bucket_id}` | [Get a bucket](/docs/files/v1/api-reference/get-bucket/) |
| DELETE | `/v1/buckets/{bucket_id}` | [Delete a bucket](/docs/files/v1/api-reference/delete-bucket/) |
| GET | `/v1/buckets/{bucket_id}/list/{prefix}` | [List files](/docs/files/v1/api-reference/list-files/) |
| PUT | `/v1/buckets/{bucket_id}/files/{name}` | [Upload a file](/docs/files/v1/api-reference/upload-file/) |
| GET | `/v1/buckets/{bucket_id}/files/{name}` | [Download a file](/docs/files/v1/api-reference/download-file/) |
| HEAD | `/v1/buckets/{bucket_id}/files/{name}` | [File headers](/docs/files/v1/api-reference/file-metadata/) |
| DELETE | `/v1/buckets/{bucket_id}/files/{name}` | [Delete a file](/docs/files/v1/api-reference/delete-file/) |
| GET | `/version` | Service version (text), without credentials |
| GET | `/openapi.json` | OpenAPI spec, without credentials |

`PATCH /v1/buckets/{bucket_id}` is registered but does nothing.

`{name}` and `{prefix}` are the rest of the path and can contain `/`.

## Objects

| Bucket field | Description |
|---|---|
| `id` | `bucket-<uuid>`, generated |
| `project_id` | Project of the bucket (empty for buckets created before projects) |
| `created_timestamp` | Unix nanoseconds |
| `owners` | User ids of the creator |
| `name` | Name (the `id` when created without one) |
| `description` | Description |

| File field | Description |
|---|---|
| `id` | `file-<uuid>`, kept when the file is replaced |
| `uuid` | Id of the stored content; changes on every upload |
| `project_id` | Project of the bucket |
| `created_timestamp`, `updated_timestamp` | Unix nanoseconds |
| `owners` | User ids of the creator |
| `status` | `available` once uploaded (`uploading` meanwhile) |
| `size` | Bytes |
| `name` | Name inside the bucket, such as `img/logo.png` |
| `bucket` | Bucket id |
| `hash_md5`, `hash_sha256` | Hex hashes of the content |
| `mime_type` | Stored type, see [Upload a file](/docs/files/v1/api-reference/upload-file/) |

## Errors

Authentication and permission errors use the platform format:

```json
{"error": {"code": "forbidden", "message": "you are not allowed to modify this resource", "hint": "only owners of the project can modify its buckets and files"}}
```

Other errors are `{"error": {"name": ..., "message": ...}}`:

```json
{"error": {"name": "NotFound", "message": "Bucket not found"}}
```

| Status | Error | Cause |
|---|---|---|
| 401 | `unauthenticated` | No credential, or an invalid one |
| 403 | `project_required` | The credential has no project |
| 403 | `forbidden` | Not an owner of the project (writes) |
| 404 | `NotFound` | The bucket does not exist or belongs to another project |
| 404 | `FileNotFound` | The file does not exist |
| 409 | | The bucket already exists |
| 500 | | Invalid bucket name or description, or a storage error |
