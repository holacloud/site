# Ejecutar Lambda con Logs

`/api/v0/run/{lambda_id}` ejecuta una lambda por su id y devuelve su salida y sus logs de consola como JSON. Está pensado para pruebas (lo usa el editor de la consola). Acepta cualquier método HTTP; la query string, las cabeceras y el cuerpo se pasan a la lambda. `param()` devuelve `""`: aquí no hay ruta.

Cualquier identidad del proyecto de la lambda puede ejecutarla. Consulta [Autenticación](../).

## Parámetros de Ruta

| Parámetro | Tipo | Descripción |
|-----------|------|-------------|
| `lambda_id` | string | Identificador de la lambda |

## Ejemplo

```bash
curl -X POST "https://lambda.hola.cloud/api/v0/run/0d9e8f7a-6b5c-4d3e-2f1a-0b9c8d7e6f5a" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"a": 1, "op": "+", "b": 2}'
```

## Respuesta

```json
{
  "body": "{\"result\":3}",
  "elapsed": "2.1ms",
  "logs": [
    {"level": "LOG", "text": "calc 1 + 2 = 3", "timestamp": 1766223000123}
  ]
}
```

| Campo | Descripción |
|-------|-------------|
| `body` | Lo que escribió la lambda, como string |
| `logs` | Sus líneas de `console` (`level` es `LOG`, `INFO`, `WARN`, `ERROR` o `DEBUG`; `timestamp` en milisegundos), y la excepción no capturada si la hay, como línea `ERROR`. `null` si no hay ninguna |
| `elapsed` | Tiempo de ejecución |

El código de estado y las cabeceras que fija la lambda (`writeStatus`, `setHeader`) también se aplican a esta respuesta. Para los lenguajes estáticos la respuesta es `{"body": "", "logs": [], "elapsed": "..."}`.

## Errores

| Estado | Cuerpo | Causa |
|--------|--------|-------|
| 400 | `{"error": "ERROR: lambda <id>: <message>"}` | El código no compila |
| 401 | `{"error": {"code": "unauthenticated", ...}}` | Sin credenciales |
| 403 | `{"error": {"code": "forbidden", ...}}` | La lambda pertenece a otro proyecto |
| 404 | `{"error": "Lambda '<id>' not found"}` | No hay ninguna lambda con ese id |
