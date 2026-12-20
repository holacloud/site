# Filtrar Logs

`GET /v1/loggers/{id}/filter` devuelve, en texto plano, las líneas guardadas que cumplen todos los parámetros `regex`. Úsalo con loggers manuales; para el logger del proyecto usa [Transmitir Eventos](/es/docs/logs/v1/api-reference/stream-events/).

## Parámetros de consulta

| Parámetro | Descripción |
|-----------|-------------|
| `regex` | Expresión regular de Go (RE2). Repítelo para exigir varias. Sin él se devuelven todas las líneas |
| `follow` | Flag: mantiene la conexión abierta y envía las nuevas líneas que coincidan |

```bash
curl -G "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/filter" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  --data-urlencode "regex=error|critical"
```

## Respuesta

`200 OK` con las líneas que coinciden:

```
error line
critical: disk full
```

Una expresión no válida devuelve un cuerpo vacío.
