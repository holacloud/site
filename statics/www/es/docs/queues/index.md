# Colas

Las colas (el servicio Tailon) son colas de mensajes sencillas en memoria, servidas en `https://queues.hola.cloud`. Los productores escriben mensajes JSON en una cola y los consumidores los leen en orden; cada mensaje se entrega a un solo lector.

## Proyectos

Las colas pertenecen al proyecto del llamante. Cada proyecto tiene su propio espacio de nombres, así que dos proyectos pueden tener una cola `jobs` cada uno, y las colas de otros proyectos responden `404`. Siempre usas el nombre de la cola, sin prefijos.

## Autenticación

Usa una API key del proyecto (cabeceras `Api-Key` y `Api-Secret`), una sesión de la consola con `X-Project` o la credencial de workload de tus lambdas y contenedores. Listar e inspeccionar colas solo requiere una identidad del proyecto; crear, borrar, escribir y leer (leer consume mensajes) requiere el rol owner (hoy todos los miembros y todas las API keys del proyecto). Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

```bash
curl "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Límites

- Las colas y los mensajes viven en memoria: si el servicio se reinicia, se pierden.
- Una cola admite hasta 10 millones de mensajes pendientes; mientras está llena, las escrituras esperan.
- Borrar colas todavía no está implementado.

## Resumen de la API

| Método | Ruta | Descripción |
|--------|------|-------------|
| POST | `/v1/queues` | Crea una cola |
| GET | `/v1/queues` | Lista los nombres de las colas del proyecto |
| GET | `/v1/queues/{name}` | Longitud y contadores de una cola |
| DELETE | `/v1/queues/{name}` | No implementado: la cola no se borra |
| POST | `/v1/queues/{name}:write` | Escribe mensajes JSON |
| GET | `/v1/queues/{name}:read` | Lee (y retira) mensajes, en NDJSON |
| GET | `/v1/clients` | Lectores y escritores conectados ahora |
| GET | `/me` | La identidad que ve el servicio |

Consulta la [referencia de la API](/es/docs/queues/v1/api-reference/).
