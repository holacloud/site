# Run

Run es el servicio de contenedores de HolaCloud. Tu servicio es un repositorio Docker del registry del proyecto: un push completo de cualquier tag lo despliega en producción. La versión anterior sigue atendiendo hasta que la nueva acepta conexiones TCP en su puerto interno y se mantiene sana durante la ventana de estabilidad; si falla, la versión anterior se mantiene.

## Primeros pasos

1. Autentícate en el registry con una API key del proyecto:

```bash
docker login run.hola.cloud -u "$HOLA_API_KEY" -p "$HOLA_API_SECRET"
```

2. Construye y sube tu imagen con un solo comando:

```bash
docker build --push -t run.hola.cloud/<project-id>/my-app:latest .
```

El primer segmento del repositorio es el project id: el push crea el servicio `<project-id>/my-app` en ese proyecto y lo despliega. Glue valida la API key, y el registry solo le deja hacer push y pull de `<project-id>/...`. La imagen y sus layers se conservan hasta que las borres en la consola.

Por defecto el contenedor debe escuchar en el puerto 8080 (`PORT` se define con el puerto interno).

## Proyectos y enrutado

- Los servicios pertenecen al proyecto de su repositorio. Un proyecto puede tener varios servicios (`<project-id>/api`, `<project-id>/web`).
- Los hosts del proyecto llegan a un servicio a través de un router `container` de Glue (`{"type": "container", "paths": ["/svc"], "config": {"service": "my-app"}}`), así que varios servicios pueden compartir un host por ruta. Consulta [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/).
- El stdout y el stderr del contenedor van a los [logs del proyecto](/es/docs/plataforma/logs-del-proyecto/) con `source: run`.
- Cada contenedor recibe `HOLA_PROJECT_ID`, `HOLA_DEPLOYMENT_ID`, `HOLA_SERVICE`, `HOLA_DOMAIN`, `HOLA_API_URL` y, cuando está activado, `HOLA_TOKEN_URL` y `HOLA_METADATA_SECRET` para obtener credenciales de workload y llamar a la plataforma sin API keys. Consulta [Identidad de workloads](/es/docs/plataforma/identidad-de-workloads/).

## Configuración

En la consola, cada servicio tiene:

- **Puerto interno** (8080 por defecto) y la **comprobación de disponibilidad**: antes de la promoción, el candidato debe aceptar TCP en el puerto interno y responder a una petición HTTP válida en `/`.
- **Recursos**: CPU, memoria, cuota de imágenes; tiempos de espera TCP, de estabilidad y de drenaje.
- **Variables de entorno**, **ficheros de configuración** (montados en solo lectura) y **volúmenes**.
- **Secretos**: variables de entorno cuyos valores la API nunca devuelve (solo sus nombres); se inyectan al crear el contenedor.
- **Imágenes**: se conservan indefinidamente y se borran a mano (las imágenes que usa un despliegue no se pueden borrar).

Cada ajuste compara el valor **aplicado** (versión activa) con el **deseado**; **Deploy changes** los aplica, y también el siguiente push.

## Operaciones

- **Historial**: cada despliegue guarda su digest y una copia de su configuración, así que un **rollback** restaura ambos (nunca los datos de los volúmenes).
- **Emergencia**: **Suspend now** quita las rutas, detiene los contenedores y bloquea los push hasta **Reactivate**.
- El estado del despliegue se muestra en la consola: aceptado no es lo mismo que disponible.

La [CLI hola](/es/docs/cli/) construye, sube, configura y enruta los contenedores declarados en `hola.yaml`, con los secretos guardados mediante `hola secrets set`.
