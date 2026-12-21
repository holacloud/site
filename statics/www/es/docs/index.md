# Documentación

Bienvenido a la documentación de HolaCloud. Aquí encontrarás guías y referencias de API para los servicios de la plataforma.

## Primeros pasos

Si eres nuevo en HolaCloud, empieza por la [Visión general de la plataforma](/es/docs/plataforma/): cada recurso pertenece a un proyecto, una sola API key del proyecto funciona con todos los servicios y Glue enruta los hosts de tu proyecto hacia tus lambdas, webs estáticas y contenedores. Después usa la [CLI hola](/es/docs/cli/) para describir tu proyecto en un fichero `hola.yaml` y desplegarlo con un solo comando.

**¿Eres nuevo?** [Despliega tu primera app](/es/docs/cli/primera-app/) lleva unos 15 minutos: clona un repositorio de inicio que usa todos los servicios (web estática, lambdas, base de datos, bucket, contenedor, configuración, secretos, logs y login de usuarios) y despliégalo en tu proyecto.

Cada servicio de abajo incluye su propia guía de inicio, documentación conceptual y una referencia API con detalles de endpoints, ejemplos de solicitud y códigos de error. Algunos servicios siguen evolucionando, por lo que conviene leer la referencia API junto con las notas respaldadas por la implementación actual.

## Plataforma

### [Visión general de la plataforma](/es/docs/plataforma/)
Proyectos, credenciales, la identidad firmada, los errores uniformes y los hosts de los servicios.

### [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/)
Las API keys del proyecto, las sesiones, la identidad que Glue firma para cada petición y a quién pertenece cada recurso.

### [Logs del proyecto](/es/docs/plataforma/logs-del-proyecto/)
El logger de cada proyecto, con los logs de las lambdas, los contenedores y el log de acceso de Glue.

### [Identidad de workloads](/es/docs/plataforma/identidad-de-workloads/)
Cómo llaman las lambdas (`hola.fetch`) y los contenedores (`HOLA_TOKEN_URL`) a la plataforma sin API keys.

### [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/)
Routers con prefijos de ruta, webs estáticas desde un bucket, routers de contenedores y la API de proyectos con API keys.

### [Despliega tu primera app (starter)](/es/docs/cli/primera-app/)
Paso a paso: clona hola-starter, crea un proyecto, inicia sesión, plan, deploy, comprueba cada servicio, secretos, logs, un segundo proyecto y desarrollo local.

### [CLI hola](/es/docs/cli/)
Proyectos como código: el manifiesto `hola.yaml`, `plan`/`deploy`, logs, una nube local con `hola dev` y un servidor MCP para agentes de IA.

## Servicios

### [InceptionDB](/es/docs/inceptiondb/)
Base de datos NoSQL documental. Almacena y consulta documentos JSON con esquema dinámico, colecciones e índices. Ideal para aplicaciones que necesitan modelos de datos flexibles.

### [Lambda](/es/docs/lambda/)
Plataforma de ejecución de funciones. Funciones JavaScript y activos estáticos servidos en las rutas de los hosts de tu proyecto.

### [Files](/es/docs/files/)
API de archivos. Sube, descarga, lista, inspecciona y elimina archivos organizados en buckets.

### [Config](/es/docs/config/)
API de configuración. Configuraciones del proyecto con entradas de texto con nombre (v0) y preferencias de cada usuario (v1).

### [InstantLogs](/es/docs/logs/)
Ingesta y streaming de logs en tiempo real. Cada proyecto tiene su propio logger; recoge logs raw o framed, filtra con expresiones regulares y transmite eventos.

### [Tailon](/es/docs/queues/)
API de colas de mensajes. Colas en memoria de cada proyecto: escribe mensajes JSON y léelos como JSON delimitado por saltos de línea.

### [Scheduler](/es/docs/scheduler/)
Cola de tareas diferidas. Encola tareas diferidas puntuales, resérvalas con leases y transmite snapshots del scheduler.

### [KVNode](/es/docs/kvnode/)
Almacén clave-valor de cada proyecto: colecciones de valores JSON con escrituras versionadas.

### [Consola](/es/docs/console/)
La consola web: proyectos, API keys, hosts y routers, y una pestaña por servicio.

### [Glue2](/es/docs/glue2/)
El gateway que está delante de todos los servicios: autentica cada petición una sola vez (sesiones, API keys del proyecto, credenciales de workload), firma la identidad del llamante, enruta hosts y rutas, y escribe el log de acceso de cada proyecto.

### [Holamail](/es/docs/holamail/)
Servidor SMTP básico de pruebas. Acepta y registra mensajes SMTP para pruebas y desarrollo.

### [Run](/es/docs/run/)
Contenedores Docker: un push al registry del proyecto despliega, y el contenedor se sirve con un router `container`. Despliega, revierte, detiene y reanuda servicios, con configuración, secretos y copias de seguridad de volúmenes.

## Referencia de API

Cada servicio incluye una sección de referencia API con:

- Descripción de endpoints y métodos HTTP
- Requisitos de autenticación
- Ejemplos de solicitud y respuesta en JSON
- Tablas de códigos de error
- Ejemplos `curl` para cada endpoint

Navega por la barra lateral para acceder a cualquier servicio o usa los enlaces de productos en la navegación superior.
