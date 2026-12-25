# Produciendo y Consumiendo

## Producir

`POST /v1/queues/{name}:write` recibe un cuerpo con uno o más valores JSON (objetos, strings, números...). Cada valor se convierte en un mensaje. Escribe un valor compacto por línea, para que los lectores reciban un mensaje por línea.

```bash
curl -X POST "https://queues.hola.cloud/v1/queues/jobs:write" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary @messages.ndjson
```

La respuesta es `204 No Content`. Si un valor no es JSON válido la respuesta es `400`, y los valores anteriores ya están en la cola.

## Consumir

`GET /v1/queues/{name}:read` retira mensajes de la cola y los envía, uno por línea, en el orden en que se escribieron. Cada mensaje se entrega a un solo lector.

```bash
curl -N "https://queues.hola.cloud/v1/queues/jobs:read" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Limit: 10"
```

- `Limit` (una cabecera, no un parámetro de consulta) es el número de mensajes que se leen; por defecto, 1000.
- La lectura espera mensajes nuevos hasta tener `Limit`, y envía cada uno en cuanto lo lee. Usa `-N` con curl para verlos a medida que llegan.
- `Wait` (una cabecera, como `20s` o `500ms`, hasta 5 minutos) es el tiempo máximo de toda la lectura. Al agotarse, la respuesta es `200` con los mensajes leídos hasta entonces, quizá ninguno. `Wait: 0s` lee solo lo que ya hay en la cola. Sin ella, la lectura espera lo que haga falta.
- Cuando el cliente se desconecta, la lectura deja de tomar mensajes. Aun así, puede perderse un mensaje enviado justo antes, y las colas viven en memoria: guarda también en una base de datos el estado del trabajo importante y repasa los pendientes de vez en cuando.
- Desde una lambda, usa un `Wait` de 5 segundos o menos y un `Limit`: `hola.fetch` se corta a los 10 segundos, y con él se pierden los mensajes ya recibidos.

## Quién puede escribir y leer

Escribir y leer requiere el rol owner del proyecto (hoy todos los miembros y todas las API keys del proyecto). Las colas de otros proyectos responden `404`.
