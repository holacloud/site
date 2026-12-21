# Collections 与 Keys

## Collection

collection 是项目中一组 key 的集合。其名称以字母或数字开头，可以包含字母、数字、`_`、`-` 和 `.`。KVNode 将其存储为 `<project-id>.<name>`，总长度最多 128 个字符，因此使用常见的项目 id 时，名称大约可以有 80 个字符；更长的名称会得到 `400 invalid_collection`。

| 操作 | 请求 |
|---|---|
| 创建（幂等） | `POST /v1/collections/{collection}` |
| 列出项目的 collection | `GET /v1/collections` |
| 删除（连同其所有 key） | `DELETE /v1/collections/{collection}` |

```bash
curl "https://kvnode.hola.cloud/v1/collections" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"collections": ["sessions", "settings"]}
```

在不存在的 collection 中写入 key 会创建该 collection。删除 collection 无法撤销；如果仍有对它的写入在等待处理，会返回 `409 collection_busy`。

## Key

路径中 `/keys/` 之后的全部内容就是 key：任意非空的 UTF-8 字符串，最长 4096 字节。key 可以包含 `/`（`users/42/profile`）。对在 URL 中有特殊含义的字符（例如 `?`、`#`、`%` 或空格）进行百分号编码。

值是任意 JSON 值，最大 1 MiB：对象、数组、字符串、数字、布尔值或 `null`。写入的请求体必须恰好是 `{"value": ...}`；其他字段会被拒绝，返回 `400 invalid_json`。

## 列出和分页

`GET /v1/collections/{collection}/keys` 按字典序返回 key 及其值：

| 参数 | 说明 |
|---|---|
| `prefix` | 只返回以它开头的 key |
| `start` | 从该 key 开始（包含） |
| `limit` | 每页条数，1 到 1000（默认 100） |

如果还有更多 key，响应中会包含 `next`：将其作为 `start` 发送即可获取下一页。

```bash
curl "https://kvnode.hola.cloud/v1/collections/sessions/keys?prefix=user:&limit=2" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{
  "items": [
    {"key": "user:1", "value": {"cart": 3}, "version": 4, "updated_at": 1797760800},
    {"key": "user:2", "value": {"cart": 0}, "version": 1, "updated_at": 1797760805}
  ],
  "next": "user:3"
}
```

## 版本和条件请求

每次写入和删除都会返回该 key 的新 `version`，同时也作为 `ETag` 标头（`"4"`）返回。读取会在响应体和 `ETag` 中返回当前版本。

| 标头 | 适用于 | 效果 |
|---|---|---|
| `If-Match: "4"` | 写入、删除 | 仅当 key 处于版本 4 时才执行；否则返回 `412 version_conflict` |
| `If-None-Match: *` | 写入 | 仅当 key 不存在时才创建；否则返回 `412 version_conflict` |
| `If-None-Match: "4"` | 读取 | 如果 key 仍处于版本 4，返回 `304 Not Modified` |
| `Idempotency-Key: <id>` | 写入、删除 | 如果该 key 的最后一次写入带有相同的 id 和请求体，KVNode 会返回那次的结果而不再重复写入（安全重试）；相同 id 但请求体不同会得到 `409 idempotency_conflict` |

示例：仅当自你读取以来没有人修改过该 key 时才更新它：

```bash
curl -X POST "https://kvnode.hola.cloud/v1/collections/sessions/keys/user:1" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -H 'If-Match: "4"' \
  -d '{"value": {"cart": 4}}'
```

写入响应中的 `seq` 是该写入在 collection 日志中的位置；它只用于比较同一个 collection 中的写入。
