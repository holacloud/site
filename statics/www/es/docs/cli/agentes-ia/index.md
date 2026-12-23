# Agentes de IA y MCP

HolaCloud está diseñado para que lo operen tanto agentes de IA como personas: una credencial, un manifiesto, una CLI, JSON en todas partes y errores que dicen cómo corregirlos.

## Documentación para agentes

- [`/llms.txt`](/llms.txt) es un índice de las páginas más útiles de este sitio, con una línea sobre cada una.
- Todas las páginas de la documentación están también disponibles en markdown plano: añade `index.md` a su URL, por ejemplo [`/es/docs/cli/index.md`](/es/docs/cli/index.md).
- `hola docs` imprime una guía concisa para agentes (el mismo texto que el recurso MCP `hola://docs`).

## La CLI con --json

- Usa siempre `--json`: un único documento JSON en stdout por comando (`hola logs`: un evento JSON por línea).
- Los errores son `{"code", "message", "hint"}`; sigue el `hint`. Los códigos de salida son estables (consulta [Comandos](/es/docs/cli/comandos/)).
- Sin terminal no hay preguntas: `deploy` aplica directamente y solo exige `--yes` si el plan borra algo.
- Las credenciales de `HOLA_API_KEY`/`HOLA_API_SECRET` nunca tocan el disco.
- No hay herramienta para iniciar sesión ni crear proyectos: con qué proyecto trabaja el servidor lo decide una persona. Un agente que puede ejecutar comandos puede lanzar `hola login --json` en segundo plano y darte la URL y el código. El servidor usa la key nueva sin reiniciarse.

Flujo recomendado:

1. Edita `hola.yaml` y los ficheros a los que apunta.
2. `hola validate --json`: corrige todos los errores.
3. `hola plan --json`: revisa `changes[].action`, `summary` y `warnings`, y cuéntale al usuario qué va a cambiar.
4. `hola deploy --json`.
5. `hola plan --exit-code` debe salir con 0 (no queda nada por cambiar).
6. `hola logs --json --tail 50` para comprobar las lambdas y los contenedores, y `hola open` para la URL.

Para probar los cambios antes, lanza [`hola dev --json`](/es/docs/cli/nube-local/) en segundo plano y trabaja contra el entorno `dev`.

## El servidor MCP

`hola mcp` es un servidor [MCP](https://modelcontextprotocol.io) (JSON-RPC 2.0 por stdin/stdout) que permite a un agente operar el proyecto de su directorio de trabajo, el de `hola.yaml`. Nunca pregunta nada y por stdout solo escribe el protocolo.

Regístralo desde el directorio del proyecto:

```sh
claude mcp add hola -- hola mcp
```

En cualquier otro cliente:

```json
{
  "mcpServers": {
    "hola": { "command": "hola", "args": ["mcp"], "env": { "HOLA_ENV": "staging" } }
  }
}
```

Herramientas (el resultado es el mismo JSON que `--json`; los errores llevan `isError` y `{code, message, hint}`):

| Herramienta | Qué hace |
|---|---|
| `hola_validate {dir?}` | `hola validate`, sin llamar a la plataforma. |
| `hola_plan {dir?, env?, prune?, skip_routers?}` | El plan, igual que `hola plan --json`. |
| `hola_deploy {dir?, env?, prune?, skip_routers?, confirm}` | Aplica el plan. Exige `confirm: true` (también para borrar con `prune`). |
| `hola_logs {env?, source?, grep?, request_id?, limit?, since?}` | Los últimos eventos (100 por defecto, 1000 como mucho, mensajes largos recortados, 256 KiB en total). Sin `follow`. |
| `hola_whoami {env?}` | El proyecto de la API key y si coincide con el entorno (sin la key). |
| `hola_open {env?}` | La URL del proyecto (no abre el navegador). |
| `hola_resources {env?}` | Lambdas, bases de datos con colecciones e índices, buckets, contenedores (estado, tag, claves de `env` y nombres de secretos, nunca valores), routers y hosts. |
| `hola_db_find {env?, database, collection, filter?, limit?}` | Consulta de solo lectura de una colección (1 documento por defecto, 200 como mucho). `filter` es un filtro (`{"name": "Ana"}`) o un cuerpo de `find` de InceptionDB (`{"index": "by-id", "value": "x"}`). |
| `hola_pull {dir, env?, force?, skip_routers?}` | `hola pull --dir`. |

Recursos: `hola://manifest` (el `hola.yaml`) y `hola://docs` (la guía para agentes).

## Reglas de seguridad

- `dir` es relativo al directorio de trabajo del servidor y tiene que quedar dentro de él, igual que las rutas del manifiesto (si no, `path_outside_root`). Solo `hola_pull` escribe ficheros, y solo en `dir`.
- Las credenciales salen de `HOLA_API_KEY`/`HOLA_API_SECRET` o de `hola login`, como en la CLI, y nunca aparecen en las respuestas.
- `hola_deploy` sin `confirm: true` no hace nada (`confirmation_required`). Usa `prune` solo cuando el usuario haya pedido borrar recursos: borra todos los `orphan` del plan, y los datos de una base de datos o una colección borrada se pierden.
- No hay herramienta para guardar secretos: los valores nunca pasan por el agente. Cuando el plan muestra `missing`, el usuario ejecuta `hola secrets set NAME` en su terminal.
- Los routers que no son de `hola` (`proxy`...) se listan sin su `config` ni sus cabeceras.

## Errores habituales

| Código | Solución |
|---|---|
| `invalid_manifest` | Ejecuta `hola_validate` y corrige todos los errores (con números de línea para las erratas) |
| `invalid_template` | `${db.x}` nombra una base de datos que no está en `databases:` |
| `missing_credentials` | `hola login` (lo aprueba una persona en el navegador) o `HOLA_API_KEY`/`HOLA_API_SECRET` |
| `unauthenticated`, `forbidden` | Key incorrecta o revocada: crea una nueva en consola > proyecto > API keys |
| `project_mismatch` | La key es de otro proyecto: corrige `project_id` o la key (`hola_whoami`) |
| `confirmation_required` | El deploy necesita `confirm: true` (CLI: `--yes` para borrar sin terminal) |
| `missing_secrets` | El usuario ejecuta `hola secrets set NAME` (nunca pases tú el valor) |
| `deploy_failed` | El contenedor terminó o falló su comprobación: `hola_logs` con `source: run`, corrige y vuelve a desplegar |
| `dev_not_running` | Arranca `hola dev` en el directorio del proyecto |
| `network_error`, `dns_error` | No se llega a la plataforma: comprueba `HOLA_DOMAIN`, `HOLA_PLATFORM_SCHEME`, `HOLA_PLATFORM_PORT` |
