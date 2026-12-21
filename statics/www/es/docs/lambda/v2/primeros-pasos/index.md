<h1>Primeros Pasos con Lambda</h1>

Esta guía crea una lambda JavaScript con la API de Lambda, la prueba y la publica en un host de tu proyecto.

## Requisitos Previos

- Un proyecto de HolaCloud y una API key del proyecto (**proyecto > API keys** en la consola), exportada como `HOLA_API_KEY` y `HOLA_API_SECRET`. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).
- [curl](https://curl.se/) instalado en tu máquina.

## Paso 1: Crear una Lambda

Una lambda JavaScript es un script: lee la petición con funciones como `query()` y escribe la respuesta con `write()` (consulta [Runtime JavaScript](../runtime/)).

```bash
curl -X POST "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "hello",
    "language": "javascript",
    "method": "GET",
    "path": "/api/hello",
    "code": "setHeader(\"Content-Type\", \"application/json\");\nwrite(JSON.stringify({ message: \"Hello, \" + (query(\"name\") || \"world\") }));"
  }'
```

Respuesta:

```json
{
  "id": "6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b",
  "created_timestamp": 1766223000123456789,
  "owner": "user-123",
  "project_id": "project-123",
  "name": "hello",
  "language": "javascript",
  "code": "setHeader(\"Content-Type\", \"application/json\");\nwrite(JSON.stringify({ message: \"Hello, \" + (query(\"name\") || \"world\") }));",
  "method": "GET",
  "path": "/api/hello"
}
```

Guarda el `id`: es el `lambda_id` de los demás endpoints.

## Paso 2: Listar Lambdas

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
[
  {"id": "6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b", "name": "hello", "method": "GET", "path": "/api/hello"}
]
```

## Paso 3: Probarla

`/api/v0/run/{lambda_id}` ejecuta la lambda y devuelve su salida junto con sus logs de consola:

```bash
curl "https://lambda.hola.cloud/api/v0/run/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b?name=Ana" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"body": "{\"message\":\"Hello, Ana\"}", "elapsed": "1.2ms", "logs": null}
```

## Paso 4: Publicarla en tu Host

Los hosts del proyecto sirven sus lambdas mediante un router `lambda`. Añade uno para `/api` a los routers del proyecto, en la consola o con la API de Projects (consulta [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/)):

```json
{"type": "lambda", "hosts": [{"name": "app.example.com"}], "paths": ["/api"], "config": {}}
```

Ahora cualquiera puede llamar a la lambda en su método y su ruta:

```bash
curl "https://app.example.com/api/hello?name=Ana"
```

```json
{"message":"Hello, Ana"}
```

La [CLI hola](/es/docs/cli/) hace todo esto a partir de un fichero `hola.yaml`: crea las lambdas desde ficheros `.js` locales y configura las rutas.

## Siguientes Pasos

- [Runtime JavaScript](../runtime/): todas las funciones disponibles para una lambda y sus límites.
- [Manejando Funciones Lambda](../manejando-funciones/): actualizar código y rutas, borrar lambdas.
- [Invocando Funciones Lambda](../invocando-funciones/): cómo las rutas coinciden con las peticiones, y los endpoints de prueba.
