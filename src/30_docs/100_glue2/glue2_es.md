# Glue2

Glue2 es el gateway de API central de HolaCloud. Autentica cada petición entrante una sola vez, resuelve el proyecto sobre el que actúa, la enruta al backend correcto y escribe el log de acceso del proyecto. Todo el tráfico hacia los servicios de HolaCloud y hacia los hosts de tus proyectos pasa por Glue2.

## Autenticación

Glue2 acepta tres tipos de credenciales:

### Sesiones
Sesiones del navegador de los usuarios de la consola (login con Google o GitHub). Las peticiones eligen su proyecto con la cabecera `X-Project: <project-id>`; Glue2 comprueba que el usuario es miembro de él.

### Claves API del proyecto
Acceso máquina a máquina con un par de clave y secreto, enviados en las cabeceras `Api-Key` y `Api-Secret`. Cada clave pertenece a un proyecto y funciona con todos los servicios.

### Credenciales de workload
Tokens `holawl1...` de corta duración, enviados como `Authorization: Bearer`, que las lambdas y los contenedores usan para llamar a la plataforma como su propio proyecto. Consulta [Identidad de workloads](/es/docs/plataforma/identidad-de-workloads/).

## Identidad firmada

Los servicios nunca ven tus credenciales. Glue2 reenvía cada petición autenticada con `X-Hola-Identity`, un token de corta duración firmado con Ed25519 que lleva el proyecto, el tipo de llamante (`user`, `apikey`, `workload`, `service`) y un id de petición. Los servicios solo confían en esa cabecera: las cabeceras de identidad que envían los clientes (`X-Glue-Authentication`, `X-Holacloud-*`) no son de confianza. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

## Enrutamiento

Glue2 enruta las peticiones por la cabecera `Host` y después por la ruta. Los servicios de la plataforma tienen sus propios hosts (`inceptiondb.hola.cloud`, `files.hola.cloud`...). Los hosts de cada proyecto los sirven los **routers** del proyecto:

| Router | Sirve |
|---|---|
| `lambda` | Las lambdas del proyecto |
| `static` | Una web estática desde un bucket del proyecto |
| `container` | Un servicio de Run del proyecto |
| `proxy` | Otro servidor HTTP |

Los routers pueden compartir un host sirviendo prefijos de ruta distintos (`/`, `/api`, `/svc`); gana el prefijo más largo que coincide. Consulta [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/).

```
┌─────────────┐     ┌──────────┐     ┌──────────────────────────┐
│   Client    │────▶│  Glue2   │────▶│ lambda / static /        │
└─────────────┘     └──────────┘     │ container / proxy router │
                           │         └──────────────────────────┘
                           ├────▶ InceptionDB
                           ├────▶ Lambda
                           ├────▶ Files
                           └────▶ InstantLogs / Run / etc.
```

## Logs de acceso

Cada petición a los hosts de un proyecto, y cada llamada que un proyecto hace a los servicios de la plataforma con sus credenciales, se registra con su host, método, ruta, estado, tamaño, duración, dirección del cliente, user agent e id de petición. El log va al [logger del proyecto](/es/docs/plataforma/logs-del-proyecto/) con `source: glue`, junto a los logs de las lambdas y los contenedores que sirvieron la petición.
