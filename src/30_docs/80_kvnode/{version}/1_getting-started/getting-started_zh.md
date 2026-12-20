# 入门

本指南创建一个 collection，写入一个 key，读取它，列出 key 并删除它们。

## 前提条件

- 一个项目 API 密钥（控制台：**project > API keys**），导出为环境变量：

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

- [curl](https://curl.se/)。

关于会话和 workload 凭证，请参阅[项目、API 密钥和身份](/zh/docs/platform/identity/)。

## 1. 创建 collection

```bash
curl -X POST "https://kvnode.hola.cloud/v1/collections/settings" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"ok": true, "collection": "settings"}
```

创建一个已存在的 collection 不会报错。写入 key 时，如有需要也会自动创建其 collection。

## 2. 写入 key

请求体是一个只有一个字段 `value` 的对象，该字段可以是任意 JSON 值：

```bash
curl -X POST "https://kvnode.hola.cloud/v1/collections/settings/keys/theme" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"value": {"mode": "dark", "font_size": 14}}'
```

```json
{"ok": true, "seq": 1, "version": 1}
```

## 3. 读取

```bash
curl "https://kvnode.hola.cloud/v1/collections/settings/keys/theme" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"key": "theme", "value": {"mode": "dark", "font_size": 14}, "version": 1, "updated_at": 1797760800}
```

`updated_at` 是以秒为单位的 Unix 时间。不存在的 key 返回 `404`。

## 4. 列出 key

```bash
curl "https://kvnode.hola.cloud/v1/collections/settings/keys?limit=10" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"items": [{"key": "theme", "value": {"mode": "dark", "font_size": 14}, "version": 1, "updated_at": 1797760800}]}
```

## 5. 删除 key 和 collection

```bash
curl -X DELETE "https://kvnode.hola.cloud/v1/collections/settings/keys/theme" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"ok": true, "seq": 2, "version": 2}
```

```bash
curl -X DELETE "https://kvnode.hola.cloud/v1/collections/settings" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"ok": true, "collection": "settings"}
```

## 后续步骤

- [Collections 与 Keys](/zh/docs/kvnode/v1/collections-and-keys/)：分页、版本和条件写入。
- [API 参考](/zh/docs/kvnode/v1/api-reference/)
