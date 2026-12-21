# Consola

La Consola es la interfaz web de HolaCloud, en [https://console.hola.cloud](https://console.hola.cloud). Reúne en un solo sitio las interfaces de los servicios de un proyecto: bases de datos, lambdas, configuración, archivos y el propio proyecto, con los logs en vivo del proyecto debajo.

![Panel de la Consola](/img/console.png)

## Funcionalidades

### Proyectos
Tras iniciar sesión con Google o GitHub ves tus proyectos y puedes crear otros nuevos. Todo lo que abras después actúa sobre el proyecto seleccionado: la consola envía el proyecto en cada petición (`X-Project`).

### Recursos del proyecto
El panel lateral lista las bases de datos de InceptionDB (con sus colecciones), los buckets de Files y las lambdas del proyecto. Cada uno se abre en su propia pestaña.

### Pestañas de servicios
Unas pestañas fijas integran la interfaz de cada servicio para el proyecto seleccionado: **InceptionDB**, **Lambdas**, **Config**, **Files** y **Projects API**. La última gestiona el proyecto: hosts y dominios, routers, owners y API keys.

### Logs en vivo
El panel inferior muestra en directo los [logs del proyecto](/es/docs/plataforma/logs-del-proyecto/) de InstantLogs: la salida de lambdas y contenedores y el log de acceso de Glue.

## Siguientes pasos

- [Primeros pasos](/es/docs/console/v1/primeros-pasos/)
- [Administrando proyectos](/es/docs/console/v1/administrando-proyectos/)
