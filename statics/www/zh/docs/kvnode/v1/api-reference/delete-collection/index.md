# 删除 collection

`DELETE /v1/collections/{collection}`

删除项目中的一个 collection 及其所有 key。该操作无法撤销。需要 owner 角色（参见[认证](/zh/docs/kvnode/v1/api-reference/)）。

## 示例

```bash
curl -X DELETE "https://kvnode.hola.cloud/v1/collections/sessions" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应 `200 OK`：

```json
{"ok": true, "collection": "sessions"}
```

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `invalid_collection` | 名称无效或过长 |
| 409 | `collection_busy` | 对该 collection 的写入仍在等待处理；请重试 |
