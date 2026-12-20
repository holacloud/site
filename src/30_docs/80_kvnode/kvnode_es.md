# KVNode

KVNode es un almacén clave-valor para valores JSON. Tu proyecto tiene sus propias **colecciones**; cada colección contiene **claves**, y cada clave un valor JSON con una versión. Cada escritura devuelve una nueva versión, que puedes usar para concurrencia optimista (`If-Match`) y lecturas condicionales (`ETag`).

La API se sirve en `https://kvnode.hola.cloud`, a través de Glue, con las mismas credenciales que el resto de la plataforma:

```bash
curl "https://kvnode.hola.cloud/v1/collections" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Cómo funciona

- **Las colecciones pertenecen al proyecto** de la credencial. Dos proyectos pueden tener cada uno una colección `sessions`: cada uno solo ve la suya. KVNode las guarda internamente como `<project-id>.<collection>`, pero tú siempre usas el nombre corto.
- **Las claves** son cualquier cadena UTF-8 no vacía de hasta 4096 bytes, `/` incluida. **Los valores** son cualquier valor JSON de hasta 1 MiB.
- **Versiones**: cada clave tiene una versión que crece con cada escritura o borrado. Las escrituras responden `{"ok": true, "seq": ..., "version": ...}` y una cabecera `ETag`.
- **Durabilidad**: las escrituras van a un write-ahead log antes de confirmarse.

Las lecturas necesitan cualquier identidad del proyecto; las escrituras y los borrados necesitan el rol owner, que hoy tienen todos los miembros y todas las API keys del proyecto. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

## Casos de uso

- Ajustes de la aplicación y feature flags.
- Almacenamiento de sesiones o de estado con lecturas rápidas por clave.
- Documentos pequeños actualizados con concurrencia optimista.

## En esta sección

- [Primeros pasos](/es/docs/kvnode/v1/primeros-pasos/): crea una colección, escribe, lee, lista y borra claves.
- [Colecciones y claves](/es/docs/kvnode/v1/colecciones-y-claves/): reglas de nombres, paginación, versiones y escrituras condicionales.
- [Referencia de la API](/es/docs/kvnode/v1/api-reference/): todos los endpoints.

## Endpoints de operador

KVNode también tiene endpoints para quien opera los nodos: estado, métricas y el stream de replicación entre nodos (`/v1/status`, `/v1/metrics`, `/metrics`, `/v1/replicate`). Necesitan tokens de operador y no están disponibles para las credenciales de proyecto, que reciben `403 forbidden`.
