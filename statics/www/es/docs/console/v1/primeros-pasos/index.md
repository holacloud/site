# Primeros pasos con la Consola

La Consola es la interfaz web de HolaCloud. Muestra los servicios de un proyecto uno al lado de otro: sus bases de datos, lambdas, configuración y archivos, los ajustes del proyecto y sus logs en vivo.

![Panel de la Consola](/img/console.png)

## Iniciar sesión

Abre [https://console.hola.cloud](https://console.hola.cloud) e inicia sesión con Google o GitHub. La sesión se guarda en una cookie para los hosts de HolaCloud, así que las interfaces de los servicios integradas en la consola también la usan.

## Elegir un proyecto

Tras iniciar sesión ves tus proyectos. Si no tienes ninguno, la consola te pide un nombre y crea el primero. Haz clic en un proyecto para abrirlo: su id pasa a la URL de la consola, y cada petición que hace la consola lo lleva en la cabecera `X-Project`.

## Trabajar con el proyecto

- El **panel lateral** lista las bases de datos (despliega una para ver sus colecciones), los buckets y las lambdas del proyecto. Haz clic en uno para abrirlo en una pestaña nueva.
- Las **pestañas** fijas integran InceptionDB, Lambdas, Config, Files y la Projects API para el proyecto seleccionado.
- El **panel de logs** de abajo muestra en directo los [logs del proyecto](/es/docs/plataforma/logs-del-proyecto/); pliégalo con su flecha.

## Usar las APIs

Todo lo que hace la consola pasa por las APIs públicas de cada servicio. Para automatizarlo, crea una API key del proyecto en la pestaña **Projects API** y llama directamente a los servicios:

```bash
curl "https://inceptiondb.hola.cloud/v1/databases" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).
