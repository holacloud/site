# Administrando proyectos y servicios

Un proyecto es el dueño de los recursos que creas en HolaCloud (bases de datos, lambdas, buckets, servicios de Run, loggers...) y de los hosts que los sirven. Todo en la consola ocurre dentro del proyecto seleccionado.

## Crear y cambiar de proyecto

La lista de proyectos aparece tras iniciar sesión y siempre que no hay ningún proyecto seleccionado. **Nuevo proyecto** pide un nombre y crea el proyecto; pasas a ser su owner y recibe un subdominio gratuito. Haz clic en cualquier proyecto para cambiar a él.

La consola usa la API de Projects con tu sesión, así que puedes hacer lo mismo desde un script:

```bash
curl -X POST "https://projects.hola.cloud/v0/projects" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"name": "My project"}'
```

`GET /v0/projects` lista tus proyectos. Crear y borrar proyectos necesita una sesión: las API keys del proyecto solo pueden leer su propio proyecto y sustituir sus routers.

## Ajustes del proyecto

La pestaña **Projects API** gestiona el proyecto seleccionado:

- **API keys**: crea, rota y borra las API keys del proyecto. Consulta [Gestionando claves API](/es/docs/glue2/v1/gestionando-claves-api/).
- **Owners**: los usuarios que pueden trabajar en el proyecto.
- **Dominios**: los hosts del proyecto, incluidos tus propios dominios después de verificarlos.
- **Routers**: qué sirve cada host y ruta (lambdas, una web estática desde un bucket, un contenedor de Run o un proxy). Consulta [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/).

## Servicios del proyecto

Las demás pestañas y el panel lateral trabajan sobre los recursos del proyecto seleccionado: bases de datos de InceptionDB, lambdas, Config, buckets de Files y los [logs del proyecto](/es/docs/plataforma/logs-del-proyecto/) en el panel inferior. Lo que puede hacer cada identidad del proyecto se explica en [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).
