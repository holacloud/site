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
- Una lectura en espera sigue tomando mensajes hasta llegar a `Limit` aunque el cliente se haya ido: esos mensajes se pierden. Ajusta `Limit` a lo que vayas a procesar.

## Quién puede escribir y leer

Escribir y leer requiere el rol owner del proyecto (hoy todos los miembros y todas las API keys del proyecto). Las colas de otros proyectos responden `404`.
