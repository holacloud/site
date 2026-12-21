# Ejecutar Lambda

`/run/{lambda_id}` ejecuta una lambda por su id y devuelve su respuesta tal cual: el estado, las cabeceras y el cuerpo que escribe la lambda. Acepta cualquier método HTTP; la query string, las cabeceras y el cuerpo se pasan a la lambda. `param()` devuelve `""`: aquí no hay ruta.

**No es público**: cualquier identidad del proyecto de la lambda puede ejecutarla (consulta [Autenticación](../)). Para exponer una lambda a cualquiera, sírvela en un host del proyecto (consulta [Invocando Funciones Lambda](../../invocando-funciones/)).

## Parámetros de Ruta

| Parámetro | Tipo | Descripción |
|-----------|------|-------------|
| `lambda_id` | string | Identificador de la lambda |

## Ejemplo

```bash
curl "https://lambda.hola.cloud/run/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b?name=Ana" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Respuesta

La propia respuesta de la lambda, por ejemplo:

```text
Hello, Ana
```

Los lenguajes estáticos responden aquí con el cuerpo vacío; se sirven en los hosts del proyecto.

## Errores

| Estado | Cuerpo | Causa |
|--------|--------|-------|
| 400 | `{"error": "ERROR: lambda <id>: <message>"}` | El código no compila |
| 401 | `{"error": {"code": "unauthenticated", ...}}` | Sin credenciales |
| 403 | `{"error": {"code": "forbidden", ...}}` | La lambda pertenece a otro proyecto |
| 404 | `{"error": "Lambda '<id>' not found"}` | No hay ninguna lambda con ese id |
