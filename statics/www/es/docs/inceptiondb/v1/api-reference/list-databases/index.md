# Listar bases de datos

`GET /v1/databases` · API key del proyecto o consola

Envía el `Api-Key` y el `Api-Secret` de una API key de **proyecto** ([consola](https://console.hola.cloud/) → tu proyecto → API keys), o llámalo desde un contenedor con su [propia credencial](/es/docs/plataforma/identidad-de-workloads/). La API key de una sola base de datos no funciona aquí.

Devuelve las bases de datos del proyecto.

```json
[{"id":"df355e63-4eb4-45cd-bcef-790755609208","name":"my-app","owners_length":1}]
```
