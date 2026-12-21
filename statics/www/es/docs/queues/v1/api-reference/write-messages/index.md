# Escribir Mensajes

`POST /v1/queues/{name}:write` añade mensajes a una cola. El cuerpo es una secuencia de valores JSON (lo habitual es uno por línea); cada valor es un mensaje. Requiere el rol owner.

```bash
curl -X POST "https://queues.hola.cloud/v1/queues/jobs:write" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary $'{"id":1,"task":"resize"}\n{"id":2,"task":"email"}\n'
```

## Respuesta

`204 No Content`.

Una cola admite hasta 10 millones de mensajes pendientes; mientras está llena, la escritura espera.

## Errores

| Estado | Cuándo |
|--------|--------|
| 400 | Un valor no es JSON válido (los valores anteriores ya se escribieron) |
| 401 | Sin credenciales |
| 403 | Sin proyecto, o el llamante no es owner |
| 404 | El proyecto no tiene ninguna cola con ese nombre |
