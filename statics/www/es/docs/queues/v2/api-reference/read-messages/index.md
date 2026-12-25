# Leer Mensajes

`GET /v1/queues/{name}:read` retira mensajes de una cola y los devuelve, uno por línea, en el orden en que se escribieron. Cada mensaje se entrega a un solo lector. Requiere el rol owner, porque leer consume mensajes.

## Cabeceras

| Cabecera | Descripción |
|----------|-------------|
| `Limit` | Número de mensajes que se leen. Por defecto `1000` |
| `Wait` | Tiempo máximo de toda la lectura, como `20s`. Máximo 5 minutos. Por defecto, sin límite |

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

La petición espera mensajes nuevos hasta haber leído `Limit`, hasta que se agota `Wait` (también `200`, quizá sin mensajes) o hasta que el cliente se desconecta.

## Errores

| Estado | Cuándo |
|--------|--------|
| 400 `invalid_wait` | `Wait` no es una duración como `20s` |
| 401 | Sin credenciales |
| 403 | Sin proyecto, o el llamante no es owner |
| 404 | El proyecto no tiene ninguna cola con ese nombre |
