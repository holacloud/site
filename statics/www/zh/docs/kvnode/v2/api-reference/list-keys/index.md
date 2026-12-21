# 列出 key

`GET /v1/collections/{collection}/keys`

按字典序逐页返回 key 及其值。需要项目凭证（参见[认证](/zh/docs/kvnode/v1/api-reference/)）。

## 查询参数

| 参数 | 说明 |
|-----------|-------------|
| `prefix` | 可选。只返回以它开头的 key |
| `start` | 可选。返回的第一个 key（包含）；使用上一页的 `next` |
| `limit` | 可选。1 到 1000；其他值使用默认值 100 |

## 示例

```bash
curl "https://kvnode.hola.cloud/v1/collections/sessions/keys?prefix=user:&limit=2" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应 `200 OK`：

```json
{
  "items": [
    {"key": "user:1", "value": {"cart": 3}, "version": 4, "updated_at": 1797760800},
    {"key": "user:2", "value": {"cart": 0}, "version": 1, "updated_at": 1797760805}
  ],
  "next": "user:3"
}
```

`next` 只在还有更多 key 时出现。

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 404 | `missing_collection` | collection 不存在 |
