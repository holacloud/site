# Obtener una base de datos

`GET /v1/databases/{databaseId}` · API key del proyecto o consola

Envía el `Api-Key` y el `Api-Secret` de una API key de **proyecto** ([consola](https://console.hola.cloud/) → tu proyecto → API keys), o llámalo desde un contenedor con su [propia credencial](/es/docs/plataforma/identidad-de-workloads/). La API key de una sola base de datos no funciona aquí.

Devuelve la base de datos. `owners` y `api_keys` (nunca sus secretos) solo aparecen para un owner identificado en la consola.

```json
{"id":"df355e63-4eb4-45cd-bcef-790755609208","name":"my-app","creation_date":"2026-10-28T05:27:03.539038505Z","owners":["owner-1"],"api_keys":[{"name":"backend","key":"4fdd0267-fded-4d51-b1a2-e7674e02126e","creation_date":"2026-10-28T05:30:12Z"}]}
```
