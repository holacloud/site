# Archive

When a block of 1 MiB is full, InstantLogs compresses it and stores it on disk. Each logger keeps up to `archive_limit` bytes (1 GiB by default); beyond that the oldest blocks are deleted. Any identity of the logger's project can read the archive.

## List archived blocks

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

Blocks are named after the moment they were completed (UTC), so they sort in chronological order.

## Download a block

`GET /v1/loggers/{id}/archive/{block}` returns the block as `application/gzip`. Its content is what the logger stored: raw lines for manual loggers, framed events for the project logger.

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/archive/2026-12-20-10-59-21-000.log.gz" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  | gunzip
```

An unknown block answers `404`.
