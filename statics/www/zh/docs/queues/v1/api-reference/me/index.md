# Me

`GET /me` 返回服务从 Glue 收到的该请求的身份。需要凭证，但不需要项目。

```bash
curl "https://queues.hola.cloud/me" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

使用项目 API 密钥时：

```json
{
  "kind": "apikey",
  "subject": "apikey:ak-123",
  "project_id": "project-123",
  "roles": ["owner"],
  "api_key": {
    "id": "ak-123",
    "name": "ci",
    "owner_id": "user-123"
  }
}
```

| 字段 | 描述 |
|-------|-------------|
| `kind` | `user`、`apikey`、`workload` 或 `service` |
| `subject` | 调用方的稳定 id |
| `project_id` | 请求所作用的项目（会话未带 `X-Project` 时不出现） |
| `roles` | 有项目时为 `owner` |
| `user` | 会话时：`id`、`nick`、`email`、`picture` |
| `api_key` | API 密钥时：`id`、`name`、`owner_id`（创建它的用户） |

没有凭证时响应为 `401 unauthenticated`。
