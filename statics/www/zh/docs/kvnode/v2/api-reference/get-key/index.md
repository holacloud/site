# 读取 key

`GET /v1/collections/{collection}/keys/{key}`

读取一个 key。`/keys/` 之后的全部内容就是 key，因此它可以包含 `/`；请对 `?`、`#`、`%` 和空格进行百分号编码。需要项目凭证（参见[认证](/zh/docs/kvnode/v1/api-reference/)）。

## 示例

```bash
curl -i "https://kvnode.hola.cloud/v1/collections/sessions/keys/user:1" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应 `200 OK`，带有 `ETag: "4"`：

```json
{"key": "user:1", "value": {"cart": 3}, "version": 4, "updated_at": 1797760800}
```

| 字段 | 说明 |
|-------|-------------|
| `key` | key |
| `value` | JSON 值，与写入时相同 |
| `version` | key 的版本；也在 `ETag` 中 |
| `updated_at` | 最后一次写入的 Unix 时间，单位为秒 |

发送 `If-None-Match: "4"`，在 key 仍处于版本 4 时会得到 `304 Not Modified`（无响应体）。

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `invalid_key` | 为空、不是 UTF-8 或超过 4096 字节 |
| 404 | `not_found` | key 或 collection 不存在 |
