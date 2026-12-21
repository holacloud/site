# Logger 统计

`GET /v1/loggers/{id}/stats` 返回 logger 自服务启动以来的运行时统计。

```bash
curl "https://instantlogs.hola.cloud/v1/loggers/$LOGGER_ID/stats" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

```json
{
    "block": {
        "chain": [
            {
                "cap": 1048576,
                "len": 17,
                "timestamp": "2026-12-20T10:00:00Z",
                "type": "bigblock"
            }
        ],
        "max_blocks": 10,
        "num_blocks": 1,
        "type": "blockchain"
    },
    "concurrent_filters": 0,
    "concurrent_ingests": 0,
    "last_regexps": ["error"],
    "total_bytes_filtered": 17,
    "total_bytes_received": 17,
    "total_bytes_sent": 11,
    "total_filters": 1,
    "total_ingests": 1
}
```

`block` 描述内存中的块；`last_regexps` 是最近 10 次过滤所用的表达式。
