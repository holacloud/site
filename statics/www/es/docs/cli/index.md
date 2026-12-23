# CLI hola

`hola` es la herramienta de línea de comandos de HolaCloud. Describe un proyecto en un fichero `hola.yaml` (bases de datos, web estática, lambdas, buckets, configuración, secretos y contenedores) y lo despliega en un entorno de forma **determinista e idempotente**: el segundo `hola deploy` no cambia nada.

Está pensada tanto para personas como para **agentes de IA**: `--json` en todos los comandos, errores JSON con `code`, `message` y `hint`, códigos de salida estables, ninguna pregunta interactiva salvo en un terminal y sin `--yes`, y un servidor MCP (`hola mcp`).

```sh
hola init                 # escribe un hola.yaml mínimo
hola login                # autoriza este terminal en el navegador
hola plan                 # qué cambiaría
hola deploy               # aplica hola.yaml
hola open                 # URL del proyecto
hola logs -f              # logs del proyecto en directo
hola dev                  # HolaCloud en local, redespliega al guardar
```

## Instalación

> **Próximamente.** El repositorio de `hola` todavía no está publicado. Será `github.com/holacloud/hola`.

Con Go 1.26 o posterior, cuando el repositorio esté publicado:

```sh
go install github.com/holacloud/hola/cmd/hola@latest
hola version
```

## Primeros pasos

La forma más rápida de empezar es [Despliega tu primera app](/es/docs/cli/primera-app/): clona [hola-starter](https://github.com/holacloud/hola-starter), una app pequeña que usa todos los servicios, y despliégala en tu proyecto paso a paso. Para empezar de cero:

1. En el directorio de tu aplicación, autoriza el terminal. El comando muestra una página y un código; en el navegador, comprueba que el código es el mismo, elige un proyecto o crea uno, y autoriza:

   ```sh
   hola login
   ```

2. Escribe el manifiesto:

   ```sh
   hola init --project my-site       # usa el proyecto que has elegido
   ```

3. Edita `hola.yaml`, compruébalo y despliega:

   ```sh
   hola validate
   hola plan
   hola deploy
   hola open
   ```

Una aplicación pequeña, una página estática con una lambda y una base de datos:

```yaml
project: guestbook

environments:
  prod: { project_id: project-... }

static: { dir: public/, path: /, spa: false, bucket: site }

lambdas:
  - { name: sign, method: POST, path: /api/sign, file: api/sign.js }

databases:
  main:
    collections:
      entries: { indexes: [ { name: by-id, field: id, type: map } ] }
```

`hola deploy` crea la base de datos, la colección y su índice, sube los ficheros de `public/` al bucket `site`, crea la lambda y configura los routers de los hosts del proyecto: la web en `/` y la lambda en `/api/sign`. En `api/sign.js`, `${db.main}` se sustituye por el id de la base de datos, y la lambda llama a InceptionDB con `hola.fetch` (consulta [Identidad de workloads](/es/docs/plataforma/identidad-de-workloads/)).

## Más información

- [Despliega tu primera app (starter)](/es/docs/cli/primera-app/): clonar, crear un proyecto, iniciar sesión, plan y deploy; después, el mismo repositorio en un segundo proyecto.
- [El manifiesto hola.yaml](/es/docs/cli/manifiesto/): todas las secciones del fichero.
- [Comandos](/es/docs/cli/comandos/): qué hace cada comando, variables de entorno y códigos de salida.
- [Nube local: hola dev](/es/docs/cli/nube-local/): ejecuta HolaCloud en tu máquina.
- [Agentes de IA y MCP](/es/docs/cli/agentes-ia/): el servidor MCP y el flujo de trabajo para agentes.
