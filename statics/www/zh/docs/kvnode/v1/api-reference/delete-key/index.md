# 删除 key

`DELETE /v1/collections/{collection}/keys/{key}`

删除一个 key。该 key 会保留其版本历史：删除操作会获得一个新版本，之后的写入会在此基础上继续递增。需要 owner 角色（参见[认证](/zh/docs/kvnode/v1/api-reference/)）。

## 标头

| 标头 | 说明 |
|--------|-------------|
| `If-Match: "<version>"` | 可选。仅当 key 处于该版本时才删除 |
| `Idempotency-Key` | 可选。使重试变得安全（参见 [Collections 与 Keys](/zh/docs/kvnode/v1/collections-and-keys/)） |

## 示例

```bash
curl -X DELETE "https://kvnode.hola.cloud/v1/collections/sessions/keys/user:1" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应 `200 OK`，新版本也会出现在 `ETag` 标头中：

```json
{"ok": true, "seq": 9, "version": 5}
```

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `invalid_precondition` | `If-Match` 或 `Idempotency-Key` 格式错误 |
| 409 | `idempotency_conflict` | `Idempotency-Key` 被用于不同的请求 |
| 412 | `version_conflict` | key 不处于 `If-Match` 指定的版本 |
