# Administrando configs

## Entradas

| Campo | Tipo | Descripción |
|---|---|---|
| `value` | string | El valor. Los números y booleanos se envían como strings (`"true"`); otros tipos JSON se rechazan. |
| `description` | string | Texto libre |
| `isSecret` | boolean | Se guarda con la entrada. No oculta el valor: cualquier identidad del proyecto lo lee. |

## Lista las configs

```bash
curl "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
[
  {
    "id": "3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c",
    "project_id": "project-123",
    "entries": {
      "database.host": {"description": "Primary database", "value": "db.example.com", "isSecret": false},
      "feature.newCheckout": {"description": "Enable the new checkout", "value": "true", "isSecret": false}
    }
  }
]
```

## Crea una config

```bash
curl -X POST "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"entries": {"database.host": {"value": "db.example.com", "description": "Primary database"}, "feature.newCheckout": {"value": "true", "description": "Enable the new checkout"}}}'
```

El servicio siempre fija `id` y `project_id`: los valores enviados en el cuerpo se ignoran. La respuesta es `201 Created`.

## Cambia una config

Las entradas de una config no se pueden modificar. `PATCH /v0/configs/{config_id}` solo acepta `name` y `description`; no forman parte de la config, así que la respuesta es la misma config. Para cambiar un valor, crea una config nueva con todas sus entradas y borra la antigua.

## Borra una config

```bash
curl -X DELETE "https://config.hola.cloud/v0/configs/3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

La respuesta es la config borrada; una config que no existe (o que pertenece a otro proyecto) responde `404`.

## Preferencias de usuario

`/v1/config` guarda un objeto JSON por usuario. Necesita una sesión de la consola (con o sin `X-Project`): las API keys y las credenciales de workload reciben `403 user_required`.

```bash
curl -X PATCH "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"theme": "dark", "sidebar": {"collapsed": true}}'
```

`PATCH` responde `200` con el cuerpo vacío y fusiona el objeto con el guardado (JSON merge patch): las claves que envías sustituyen sus valores, las demás se conservan, y `null` borra una clave.

```bash
curl -X PATCH "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"sidebar": null}'
```

```bash
curl "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

```json
{
  "sidebar": {"collapsed": true},
  "theme": "dark"
}
```
