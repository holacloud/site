# 写入 key

`POST /v1/collections/{collection}/keys/{key}`

创建或替换一个 key 的值。如果 collection 不存在会自动创建。需要 owner 角色（参见[认证](/zh/docs/kvnode/v1/api-reference/)）。

## 请求体

恰好一个只含一个字段的 JSON 对象：

| 字段 | 类型 | 说明 |
|-------|------|-------------|
| `value` | 任意 JSON | 必填。最大 1 MiB |

## 标头

| 标头 | 说明 |
|--------|-------------|
| `If-Match: "<version>"` | 可选。仅当 key 处于该版本时才写入 |
| `If-None-Match: *` | 可选。仅当 key 不存在时才写入 |
| `Idempotency-Key` | 可选。使重试变得安全（参见 [Collections 与 Keys](/zh/docs/kvnode/v1/collections-and-keys/)） |

## 示例

```bash
curl -X POST "https://kvnode.hola.cloud/v1/collections/sessions/keys/user:1" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"value": {"cart": 3}}'
```

响应 `200 OK`，新版本也会出现在 `ETag` 标头中：

```json
{"ok": true, "seq": 8, "version": 4}
```

`version` 是该 key 的新版本；`seq` 是该写入在 collection 日志中的位置。

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `invalid_json` | 缺少 `value`、有多余字段或 JSON 无效 |
| 400 | `invalid_key` | 为空、不是 UTF-8 或超过 4096 字节 |
| 400 | `invalid_precondition` | 前置条件标头格式错误 |
| 409 | `idempotency_conflict` | `Idempotency-Key` 被用于不同的请求 |
| 412 | `version_conflict` | 前置条件失败 |
| 413 | `value_too_large` | 值大于 1 MiB |
| 507 | `dataset_capacity_exceeded` | 节点已满 |
