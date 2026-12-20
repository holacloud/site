<h1>Arquitectura y Enrutamiento</h1>

Glue2 es el proxy inverso central que se sitúa delante de todos los servicios de HolaCloud. Todo el tráfico entrante (ya venga de usuarios del navegador, de clientes de la API o de servicios internos) pasa por Glue2 antes de llegar a su destino.

## Proxy inverso

Glue2 funciona como un proxy inverso de capa 7. Termina TLS, inspecciona cada petición, autentica al llamante y después reenvía la petición al servicio backend correspondiente. Ningún tráfico externo llega directamente a los servicios de HolaCloud; Glue2 es el único punto de entrada.

```
Client ──▶ Glue2 (auth check) ──▶ Backend Service
              │
              ├──▶ InceptionDB
              ├──▶ Lambda
              ├──▶ Files
              ├──▶ Config
              ├──▶ KVNode
              ├──▶ Scheduler
              └──▶ Logs
```

## Enrutamiento por host virtual

Glue2 enruta las peticiones según la cabecera `Host`. Los servicios de la plataforma tienen hosts reservados:

| Host | Servicio |
|------|----------|
| `console.hola.cloud` | Consola de HolaCloud |
| `projects.hola.cloud` | API de proyectos (proyectos, claves API, hosts, routers) |
| `inceptiondb.hola.cloud` | InceptionDB |
| `lambda.hola.cloud` | API de gestión de Lambda |
| `files.hola.cloud` | Files |
| `instantlogs.hola.cloud` | InstantLogs |
| `run.hola.cloud` | Registry y consola de Run |

Todos los demás hosts pertenecen a un proyecto: el subdominio que recibe el proyecto al crearse, o un dominio propio verificado para él. Cada host de un proyecto lo sirven los routers del proyecto (`lambda`, `static`, `container` o `proxy`), que pueden repartir un host por prefijo de ruta. Consulta [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/).

## Flujo del proxy

1. El cliente envía una petición HTTP a un host de la plataforma o a un host de un proyecto.
2. Glue2 termina la conexión TLS y lee la cabecera `Host`.
3. Glue2 autentica al llamante (cookie de sesión, clave API del proyecto o credencial de workload) y resuelve el proyecto sobre el que actúa la petición. Una credencial inválida se rechaza con `401`.
4. Para un host de proyecto, Glue2 elige el router por el prefijo de ruta más largo que coincide.
5. Glue2 elimina las cabeceras de identidad enviadas por el cliente y añade su identidad firmada.
6. La petición se reenvía al servicio backend.
7. La respuesta del backend se transmite de vuelta al cliente, y Glue2 escribe el log de acceso del proyecto.

## Cabeceras reenviadas

Al reenviar a un backend, Glue2 pone:

| Cabecera | Descripción |
|------------|-------------|
| `X-Hola-Identity` | Identidad del llamante firmada con Ed25519: proyecto, tipo (`user`, `apikey`, `workload`, `service`), usuario, roles e id de petición. Válida durante 60 segundos, solo para el host al que se dirige |
| `X-Request-Id` | Id de la petición, también en la identidad y en el log de acceso |
| `X-Holacloud-Project-Id` | El proyecto al que pertenece la ruta (Glue2 siempre la pone; los valores del cliente se eliminan) |
| `X-Holacloud-Service` | En los routers `container`, el servicio de Run que debe servir la petición |
| `X-Forwarded-For` | Dirección IP original del cliente |
| `X-Forwarded-Proto` | Protocolo original (`http` o `https`) |

Los servicios verifican `X-Hola-Identity` con las claves públicas de Glue2 (`https://glue2.hola.cloud/.well-known/hola-identity-keys`) y no confían en ninguna otra cabecera de identidad. La cabecera `Authorization` de las credenciales de workload nunca se reenvía. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

## Endpoints de administración V0

Glue2 expone un conjunto de endpoints de administración bajo `/v0/`:

### Listar hosts virtuales

```bash
curl "https://api.hola.cloud/v0/virtualhosts" \
```

```json
["my-project.hola.cloud", "api.my-project.hola.cloud"]
```

### Estadísticas de tráfico

```bash
curl "https://api.hola.cloud/v0/stats" \
```

### Estado de salud del backend

```bash
curl "https://api.hola.cloud/v0/status" \
```

```json
[
  {
    "id": "project-123",
    "name": "My Project",
    "host": "my-project.hola.cloud",
    "status": 200,
    "statusText": "200 OK"
  }
]
```

## Siguientes pasos

- Aprende sobre los mecanismos de autenticación en [Autenticación](/es/docs/glue2/v1/autenticacion/).
- Aprende a gestionar claves API en [Gestión de claves API](/es/docs/glue2/v1/gestionando-claves-api/).
