# Crear una base de datos

`POST /v1/databases` · API key del proyecto o consola

Envía el `Api-Key` y el `Api-Secret` de una API key de **proyecto** ([consola](https://console.hola.cloud/) → tu proyecto → API keys), o llámalo desde un contenedor con su [propia credencial](/es/docs/plataforma/identidad-de-workloads/). La API key de una sola base de datos no funciona aquí.

| Campo del cuerpo | Tipo | Significado |
|---|---|---|
| `name` | string | Nombre de la base de datos. |

Cuerpo de la petición:

```json
{"name": "my-app"}
```

Respuesta `201 Created`. El `id` es el valor de `INCEPTIONDB_DATABASE`:

```json
{"id":"df355e63-4eb4-45cd-bcef-790755609208","name":"my-app","creation_date":"2026-10-28T05:27:03.539038505Z"}
```
