# Archivo

Cuando un bloque de 1 MiB se llena, InstantLogs lo comprime y lo guarda en disco. Cada logger guarda hasta `archive_limit` bytes (1 GiB por defecto); a partir de ahí se borran los bloques más antiguos. Cualquier identidad del proyecto del logger puede leer el archivo.

## Listar los bloques archivados

`GET /v1/loggers/{id}/archive`

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/archive" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{
  "bytes": 312480,
  "limit": 1073741824,
  "blocks": [
    {
      "name": "2026-12-20-10-59-21-000.log.gz",
      "size": 312480,
      "date": "2026-12-20T10:59:21Z"
    }
  ]
}
```

Los bloques se nombran por el momento en que se completaron (UTC), así que se ordenan cronológicamente.

## Descargar un bloque

`GET /v1/loggers/{id}/archive/{block}` devuelve el bloque como `application/gzip`. Su contenido es lo que guardó el logger: líneas en crudo en los loggers manuales y eventos enmarcados en el logger del proyecto.

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/archive/2026-12-20-10-59-21-000.log.gz" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  | gunzip
```

Un bloque desconocido responde `404`.
