# Vista Previa Mux

`/mux/{project_id}/*` sirve las rutas de un proyecto en el host de la API de Lambda, comparando método y ruta igual que los hosts del proyecto: `/mux/project-123/api/hello` lo sirve la lambda con la ruta `/api/hello`. El editor de la consola lo usa para previsualizar lambdas.

Está restringido a propósito, porque se ejecuta en el origen de la API de Lambda, donde la sesión del visitante es válida:

- Requiere una **sesión de usuario** (una cookie de la consola). Con una API key o un workload, toda ruta que coincida responde `403`.
- Solo sirve las lambdas **creadas por el usuario que llama**. Una ruta de una lambda creada por otra persona responde `403 forbidden`, con la indicación de usar el dominio del proyecto.

Para llamar a las lambdas de un proyecto, usa sus hosts (consulta [Invocando Funciones Lambda](../../invocando-funciones/)).

## Parámetros de Ruta

| Parámetro | Tipo | Descripción |
|-----------|------|-------------|
| `project_id` | string | El id del proyecto (para las lambdas creadas antes de los proyectos, el id de usuario del owner) |
| `*` | path | La ruta |

## Ejemplo

```bash
curl "https://lambda.hola.cloud/mux/project-123/api/hello?name=Ana" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## Respuesta

La propia respuesta de la lambda. Si ninguna lambda sirve la ruta, `404` `lambda_not_found`; si existe con otros métodos, `405` `method_not_allowed`. Ver [Invocando funciones](/es/docs/lambda/v1/invocando-funciones/).

## Errores

| Estado | Código | Causa |
|--------|--------|-------|
| 401 | `unauthenticated` | Sin credenciales |
| 403 | `forbidden` | La lambda que coincide no la creó el usuario que llama |
