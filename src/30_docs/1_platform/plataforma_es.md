# Visión general de la plataforma

HolaCloud es un conjunto de servicios (bases de datos, funciones, ficheros, logs, contenedores...) detrás de un único gateway, Glue. Esta sección explica lo que tienen en común: proyectos, credenciales, identidad, logs y enrutado. Léela antes de la documentación de cada servicio.

## Todo pertenece a un proyecto

Un **proyecto** es la unidad de propiedad. Cada recurso que creas (una base de datos, una lambda, un bucket, un logger, un servicio de contenedores...) pertenece al proyecto de la credencial que lo creó, y cada API key pertenece exactamente a un proyecto. Un proyecto tiene también sus propios logs y sus propios hosts.

Usa un proyecto por entorno: staging y producción son dos proyectos distintos, cada uno con sus propias API keys.

## Eliminar y restaurar un proyecto

Al eliminar un proyecto dejan de funcionar sus hosts y sus API keys, y sus contenedores se detienen. Sus datos se conservan **30 días**. Durante ese tiempo cualquier propietario puede restaurarlo en la consola, en **Proyectos**, bajo «Proyectos eliminados», y vuelve como estaba: datos, configuración, API keys, hosts y los contenedores que estaban en marcha.

- Pasados los 30 días se borran todos sus datos **definitivamente**, y ya no se puede restaurar. Las copias de seguridad de la plataforma pueden conservarlos hasta que caducan, y en los ficheros internos de la plataforma pueden quedar restos, inaccesibles desde cualquier API, del código de tus lambdas, tu configuración, tus secretos (cifrados) y los nombres de tus archivos.
- Mientras está eliminado no cuenta para el límite de proyectos de tu plan. Para restaurarlo necesitas tener sitio para uno más.
- Otro proyecto puede usar sus dominios mientras tanto. En ese caso, se restaura sin esos dominios.
- Lo que está solo en memoria no se conserva si el servicio se reinicia: los mensajes de Queues y las tareas de Scheduler.
- Si lo eliminó la administración de la plataforma, solo ella puede restaurarlo.

## Un gateway, una credencial

Todo el tráfico hacia la plataforma pasa por Glue: los hosts de los servicios (`<service>.hola.cloud`) y los hosts de tus proyectos. Glue autentica la petición una sola vez, resuelve su proyecto y la reenvía al servicio con una identidad firmada. Los servicios no tienen credenciales propias: la misma API key del proyecto funciona con todos ellos.

| Host | Servicio |
|---|---|
| `console.hola.cloud` | Consola web |
| `projects.hola.cloud` | API de proyectos: proyectos, API keys, hosts y routers |
| `inceptiondb.hola.cloud` | InceptionDB |
| `lambda.hola.cloud` | API de gestión de Lambda |
| `files.hola.cloud` | Files |
| `instantlogs.hola.cloud` | InstantLogs |
| `run.hola.cloud` | Run: API y registry de Docker |
| `config.hola.cloud` | Config |
| `scheduler.hola.cloud` | Scheduler |
| `queues.hola.cloud` | Queues |
| `kvnode.hola.cloud` | KVNode |
| `glue2.hola.cloud` | API de Glue2: claves de identidad, uso |

Hay tres tipos de credenciales:

| Credencial | Se envía como | La usan |
|---|---|---|
| Sesión del navegador | Cookie, más `X-Project: <project-id>` para elegir el proyecto | Las personas en la consola |
| API key del proyecto | Cabeceras `Api-Key` y `Api-Secret` | Scripts, CI, la CLI `hola`, tus servidores |
| Credencial de workload | `Authorization: Bearer holawl1...` | El código que se ejecuta en HolaCloud (lambdas, contenedores) |

```bash
curl "https://instantlogs.hola.cloud/v1/project/logger" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Errores

Los errores de autenticación y de proyecto tienen la misma forma JSON en todos los servicios:

```json
{"error": {"code": "project_required", "message": "...", "hint": "...", "docs_url": "...", "request_id": "..."}}
```

| Estado | Código | Significado |
|---|---|---|
| 401 | `unauthenticated` | No hay credencial, o es inválida o ha caducado |
| 403 | `project_required` | La credencial no tiene proyecto (una sesión sin `X-Project`) |
| 403 | `forbidden` | La credencial pertenece al proyecto pero no puede hacer esto |

`code` es estable, así que los programas (y los agentes de IA) pueden decidir en función de él; `hint` dice cómo corregir el error.

## En esta sección

- [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/): las API keys del proyecto, las sesiones, la identidad que firma Glue y a quién pertenece cada cosa.
- [Logs del proyecto](/es/docs/plataforma/logs-del-proyecto/): el logger de cada proyecto, con los logs de las lambdas, los contenedores y Glue.
- [Identidad de workloads](/es/docs/plataforma/identidad-de-workloads/): cómo llaman las lambdas y los contenedores a la plataforma sin API keys.
- [Verificar quién llama a tu contenedor](/es/docs/plataforma/verificar-identidad/): la identidad firmada, con código para Go.
- [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/): routers, prefijos de ruta, webs estáticas desde un bucket y contenedores.

Para describir un proyecto entero como código y desplegarlo con un solo comando, consulta la [CLI hola](/es/docs/cli/).

## Otras instalaciones

`hola.cloud` es el dominio por defecto de la plataforma. Otras instalaciones (por ejemplo, una plataforma de staging) usan su propio dominio, y todos los hosts de estas páginas cambian con él: `console.<domain>`, `inceptiondb.<domain>`, etc.
