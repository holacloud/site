# Fake API

Fixed mock responses that let the Console run without the real services. The interface uses them only when it is opened on `localhost` (`make run` in the console repository, `http://localhost:8080`); everywhere else it calls the real APIs.

They need no credentials and always return the same data: they are not connected to your projects.

## Routes

| Method | Path | Replaces |
|--------|------|----------|
| `GET` | `/fakeapi/authapi/auth/me` | The signed-in user |
| `GET` | `/fakeapi/projectsapi/v0/projects` | `GET https://projects.hola.cloud/v0/projects` |
| `GET` | `/fakeapi/projectsapi/v0/projects/{projectid}` | `GET https://projects.hola.cloud/v0/projects/{projectid}` |
| `GET` | `/fakeapi/inceptionapi/v1/databases` | `GET https://inceptiondb.hola.cloud/v1/databases` |
| `GET` | `/fakeapi/inceptionapi/v1/databases/{databaseid}/collections` | `GET https://inceptiondb.hola.cloud/v1/databases/{databaseid}/collections` |
| `GET` | `/fakeapi/lambdasapi/api/v0/lambdas` | `GET https://lambda.hola.cloud/api/v0/lambdas` |
| `GET` | `/fakeapi/filesapi/v1/buckets` | `GET https://files.hola.cloud/v1/buckets` |

Any other path under `/fakeapi/` answers `404`.

## Example

```bash
curl "https://console.hola.cloud/fakeapi/authapi/auth/me"
```

```json
{
  "email": "fulanez@gmail.com",
  "id": "user-1234",
  "nick": "fulanez",
  "picture": "https://lh3.googleusercontent.com/a-/ACNPEu8h8e8wfcL1Hsk4JbFsROFXIBNIllOFLLPnWEDWV2s=s96-c"
}
```

```bash
curl "https://console.hola.cloud/fakeapi/lambdasapi/api/v0/lambdas"
```

```json
[
  {
    "id": "a663e1f1-e5cb-4fc2-b846-53f2cc7574c9",
    "method": "GET",
    "name": "Index",
    "path": "/"
  }
]
```

The real response has more items; the example shows the first one.
