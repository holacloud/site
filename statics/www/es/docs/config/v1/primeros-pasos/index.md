# Primeros pasos

Esta guía crea una config del proyecto, la lee desde la API y desde una lambda, y la borra. Necesitas una API key del proyecto: créala en la consola (**project > API keys**) y guárdala en dos variables de entorno.

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

## 1. Crea una config

```bash
curl -X POST "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"entries": {"database.host": {"value": "db.example.com", "description": "Primary database"}, "feature.newCheckout": {"value": "true", "description": "Enable the new checkout"}}}'
```

La respuesta es `201 Created` con la config nueva:

```json
{
  "id": "3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c",
  "project_id": "project-123",
  "entries": {
    "database.host": {"description": "Primary database", "value": "db.example.com", "isSecret": false},
    "feature.newCheckout": {"description": "Enable the new checkout", "value": "true", "isSecret": false}
  }
}
```

La config pertenece al proyecto de la API key. Todos los `value` son strings.

## 2. Léela

```bash
curl "https://config.hola.cloud/v0/configs/3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

`GET /v0/configs` lista todas las configs del proyecto.

## 3. Léela desde una lambda

El código que se ejecuta en HolaCloud lee las configs de su proyecto con su credencial de workload, sin API keys (consulta [Identidad de workloads](/es/docs/plataforma/identidad-de-workloads/)):

```javascript
var r = hola.fetch("config", "/v0/configs/3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c", { method: "GET" });
if (r.error || r.statusCode >= 300) {
  console.error("config failed: " + (r.error || r.body));
}
var config = JSON.parse(r.body);
var dbHost = config.entries["database.host"].value;
```

## 4. Bórrala

```bash
curl -X DELETE "https://config.hola.cloud/v0/configs/3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

La respuesta es la config borrada.

## Siguientes pasos

- [Administrando configs](/es/docs/config/v1/administrando-configs/): cambiar configs y preferencias de usuario.
- La [referencia de la API](/es/docs/config/v1/api-reference/).
