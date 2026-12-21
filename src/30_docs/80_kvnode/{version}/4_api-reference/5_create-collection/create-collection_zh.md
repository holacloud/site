# 创建 collection

`POST /v1/collections/{collection}`

在项目中创建一个 collection。该操作是幂等的：collection 已存在不会报错。写入 key 时也会创建其 collection，因此此调用是可选的。需要 owner 角色（参见[认证](/zh/docs/kvnode/v1/api-reference/)）。

名称以字母或数字开头，包含字母、数字、`_`、`-` 或 `.`；加上项目 id 后必须不超过 128 个字符（参见 [Collections 与 Keys](/zh/docs/kvnode/v1/collections-and-keys/)）。

## 示例

```bash
curl -X POST "https://kvnode.hola.cloud/v1/collections/sessions" \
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
| 507 | `dataset_capacity_exceeded` | 节点无法再容纳更多 collection |
