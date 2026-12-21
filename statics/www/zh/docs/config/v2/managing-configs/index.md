# 管理 Config

## 条目

| 字段 | 类型 | 描述 |
|---|---|---|
| `value` | string | 值。数字和布尔值以字符串形式发送（`"true"`）；其他 JSON 类型会被拒绝。 |
| `description` | string | 自由文本 |
| `isSecret` | boolean | 随条目一起存储。它不会隐藏值：项目的任何身份都能读取。 |

## 列出配置

```bash
curl "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
[
  {
    "id": "3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c",
    "project_id": "project-123",
    "entries": {
      "database.host": {"description": "Primary database", "value": "db.example.com", "isSecret": false},
      "feature.newCheckout": {"description": "Enable the new checkout", "value": "true", "isSecret": false}
    }
  }
]
```

## 创建配置

```bash
curl -X POST "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"entries": {"database.host": {"value": "db.example.com", "description": "Primary database"}, "feature.newCheckout": {"value": "true", "description": "Enable the new checkout"}}}'
```

`id` 和 `project_id` 始终由服务设置：请求体中发送的值会被忽略。响应为 `201 Created`。

## 修改配置

配置的条目无法修改。`PATCH /v0/configs/{config_id}` 只接受 `name` 和 `description`；它们不属于配置的一部分，因此响应仍是同一个配置。要修改某个值，请创建一个包含全部条目的新配置，并删除旧配置。

## 删除配置

```bash
curl -X DELETE "https://config.hola.cloud/v0/configs/3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应是被删除的配置；不存在（或属于其他项目）的配置返回 `404`。

## 用户偏好

`/v1/config` 为每个用户保存一个 JSON 对象。它需要控制台会话（带或不带 `X-Project` 均可）：API 密钥和 workload 凭证会收到 `403 user_required`。

```bash
curl -X PATCH "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"theme": "dark", "sidebar": {"collapsed": true}}'
```

`PATCH` 返回 `200`，响应体为空，并将该对象合并到已存储的对象中（JSON merge patch）：你发送的键会替换其值，其他键保持不变，`null` 会删除一个键。

```bash
curl -X PATCH "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"sidebar": null}'
```

```bash
curl "https://config.hola.cloud/v1/config" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

```json
{
  "sidebar": {"collapsed": true},
  "theme": "dark"
}
```
