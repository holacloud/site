# 列出 collection

`GET /v1/collections`

按字母顺序返回项目中 collection 的名称。需要项目凭证（参见[认证](/zh/docs/kvnode/v1/api-reference/)）。

## 示例

```bash
curl "https://kvnode.hola.cloud/v1/collections" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应 `200 OK`：

```json
{"collections": ["sessions", "settings"]}
```

只会列出项目的 collection，并使用它们的短名称。
