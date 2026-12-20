# Primeros Pasos

Esta guía crea una cola, escribe mensajes y los lee con una API key del proyecto. Crea la key en la consola (**proyecto > API keys**) y expórtala:

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

## 1. Crea una cola

```bash
curl -X POST "https://queues.hola.cloud/v1/queues" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"name": "jobs"}'
```

La respuesta es `201 Created` con el cuerpo vacío.

## 2. Escribe mensajes

El cuerpo es una secuencia de valores JSON, uno por línea:

```bash
curl -X POST "https://queues.hola.cloud/v1/queues/jobs:write" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-binary $'{"id":1,"task":"resize"}\n{"id":2,"task":"email"}\n'
```

La respuesta es `204 No Content`.

## 3. Lee mensajes

Leer retira los mensajes de la cola. La cabecera `Limit` indica cuántos leer:

```bash
curl "https://queues.hola.cloud/v1/queues/jobs:read" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Limit: 2"
```

```
{"id":1,"task":"resize"}
{"id":2,"task":"email"}
```

Una lectura espera hasta tener `Limit` mensajes (1000 por defecto), así que indícalo siempre.

## Siguientes pasos

- [Administrando Colas](/es/docs/queues/v1/administrando-colas/)
- [Produciendo y Consumiendo](/es/docs/queues/v1/produciendo-consumiendo/)
- [Referencia de la API](/es/docs/queues/v1/api-reference/)
