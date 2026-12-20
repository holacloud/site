# Primeros pasos

Esta guía crea una colección, escribe una clave, la lee, lista claves y las borra.

## Requisitos previos

- Una API key del proyecto (consola: **proyecto > API keys**), exportada como variables de entorno:

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

- [curl](https://curl.se/).

Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/) para sesiones y credenciales de workload.

## 1. Crea una colección

```bash
curl -X POST "https://kvnode.hola.cloud/v1/collections/settings" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"ok": true, "collection": "settings"}
```

Crear una colección que ya existe no es un error. Escribir una clave también crea su colección si hace falta.

## 2. Escribe una clave

El cuerpo es un objeto con un único campo, `value`, que contiene cualquier valor JSON:

```bash
curl -X POST "https://kvnode.hola.cloud/v1/collections/settings/keys/theme" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"value": {"mode": "dark", "font_size": 14}}'
```

```json
{"ok": true, "seq": 1, "version": 1}
```

## 3. Léela

```bash
curl "https://kvnode.hola.cloud/v1/collections/settings/keys/theme" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"key": "theme", "value": {"mode": "dark", "font_size": 14}, "version": 1, "updated_at": 1797760800}
```

`updated_at` es una hora Unix en segundos. Una clave que no existe responde `404`.

## 4. Lista las claves

```bash
curl "https://kvnode.hola.cloud/v1/collections/settings/keys?limit=10" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"items": [{"key": "theme", "value": {"mode": "dark", "font_size": 14}, "version": 1, "updated_at": 1797760800}]}
```

## 5. Borra la clave y la colección

```bash
curl -X DELETE "https://kvnode.hola.cloud/v1/collections/settings/keys/theme" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"ok": true, "seq": 2, "version": 2}
```

```bash
curl -X DELETE "https://kvnode.hola.cloud/v1/collections/settings" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"ok": true, "collection": "settings"}
```

## Siguientes pasos

- [Colecciones y claves](/es/docs/kvnode/v1/colecciones-y-claves/): paginación, versiones y escrituras condicionales.
- [Referencia de la API](/es/docs/kvnode/v1/api-reference/)
