# Fake API

Respuestas simuladas fijas que permiten ejecutar la Consola sin los servicios reales. La interfaz solo las usa cuando se abre en `localhost` (`make run` en el repositorio de la consola, `http://localhost:8080`); en cualquier otro sitio llama a las APIs reales.

No necesitan credenciales y siempre devuelven los mismos datos: no están conectadas a tus proyectos.

## Rutas

| Método | Ruta | Sustituye a |
|--------|------|----------|
| `GET` | `/fakeapi/authapi/auth/me` | El usuario con la sesión iniciada |
| `GET` | `/fakeapi/projectsapi/v0/projects` | `GET https://projects.hola.cloud/v0/projects` |
| `GET` | `/fakeapi/projectsapi/v0/projects/{projectid}` | `GET https://projects.hola.cloud/v0/projects/{projectid}` |
| `GET` | `/fakeapi/inceptionapi/v1/databases` | `GET https://inceptiondb.hola.cloud/v1/databases` |
| `GET` | `/fakeapi/inceptionapi/v1/databases/{databaseid}/collections` | `GET https://inceptiondb.hola.cloud/v1/databases/{databaseid}/collections` |
| `GET` | `/fakeapi/lambdasapi/api/v0/lambdas` | `GET https://lambda.hola.cloud/api/v0/lambdas` |
| `GET` | `/fakeapi/filesapi/v1/buckets` | `GET https://files.hola.cloud/v1/buckets` |

Cualquier otra ruta bajo `/fakeapi/` responde `404`.

## Ejemplo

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

La respuesta real tiene más elementos; el ejemplo muestra el primero.
