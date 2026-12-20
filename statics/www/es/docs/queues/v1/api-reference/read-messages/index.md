# Leer Mensajes

`GET /v1/queues/{name}:read` retira mensajes de una cola y los devuelve, uno por línea, en el orden en que se escribieron. Cada mensaje se entrega a un solo lector. Requiere el rol owner, porque leer consume mensajes.

## Cabeceras

| Cabecera | Descripción |
|----------|-------------|
| `Limit` | Número de mensajes que se leen. Por defecto `1000` |

```bash
curl -N "https://queues.hola.cloud/v1/queues/jobs:read" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Limit: 2"
```

## Respuesta

`200 OK`. Cada mensaje se envía en cuanto se lee, seguido de un salto de línea:

```
{"id":1,"task":"resize"}
{"id":2,"task":"email"}
```

La petición espera mensajes nuevos hasta haber leído `Limit`. Una lectura en espera sigue tomando mensajes hasta entonces aunque el cliente se haya desconectado, y esos mensajes se pierden: ajusta `Limit` a lo que vayas a procesar.

## Errores

| Estado | Cuándo |
|--------|--------|
| 401 | Sin credenciales |
| 403 | Sin proyecto, o el llamante no es owner |
| 404 | El proyecto no tiene ninguna cola con ese nombre |
