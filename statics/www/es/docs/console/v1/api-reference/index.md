# Referencia de API de la Consola

La Consola es una aplicación web servida en `https://console.hola.cloud`. No tiene una API propia para tus recursos: la interfaz llama a las APIs públicas de cada servicio (`projects.hola.cloud`, `inceptiondb.hola.cloud`, `lambda.hola.cloud`, `files.hola.cloud`...) con tu sesión y la cabecera `X-Project`.

## Autenticación

Los endpoints de abajo son públicos y no necesitan credenciales. Para trabajar con tus recursos desde un script, llama a los servicios con una API key del proyecto: consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

## Endpoints

| Método | Ruta | Descripción |
|--------|------|-------------|
| `GET` | `/version` | [Versión de la Consola](/es/docs/console/v1/api-reference/get-version/) |
| `GET` | `/fakeapi/...` | [Datos de demostración fijos para el desarrollo local](/es/docs/console/v1/api-reference/fake-api/) |
