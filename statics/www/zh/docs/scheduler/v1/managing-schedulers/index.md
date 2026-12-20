# 管理 scheduler

scheduler 是项目中的一个具名队列。它的 id 由你选择，并且只在项目内唯一：其他项目可以拥有同名的 scheduler。

所有示例都使用项目 API 密钥；参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

## 创建

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"id": "emails", "display_name": "Emails", "description": "Outgoing email jobs"}'
```

- `id`（必填）：最多 64 个字母、数字、`-` 或 `_`。
- `display_name`（可选，最多 128 个字符）和 `description`（可选，最多 512 个字符）。

响应 `201 Created` 并返回该 scheduler；如果项目中已存在该 id，则返回 `409 conflict`。

## 默认 scheduler

每个项目都有一个名为 `default` 的 scheduler。它在首次使用时创建（列出 scheduler 或调用 `/schedulers/default/...`），且不能删除。

## 列出

```bash
curl "https://scheduler.hola.cloud/schedulers?search=mail" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

`search`（或 `q`）是可选的，按不区分大小写的方式匹配 id、显示名称或描述。

```json
{
  "default_scheduler_id": "default",
  "schedulers": [
    {
      "id": "emails",
      "project_id": "project-123",
      "ready": true,
      "scheduled": 3,
      "inflight": 1,
      "display_name": "Emails",
      "description": "Outgoing email jobs",
      "created_at": "2026-12-20T10:00:00Z",
      "updated_at": "2026-12-20T10:00:00Z"
    }
  ]
}
```

只会列出你项目中的 scheduler。`scheduled` 和 `inflight` 是当前的任务数量。

## 获取

```bash
curl "https://scheduler.hola.cloud/schedulers/emails" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

返回 `{"scheduler": {...}}`，或 `404 not_found`。

## 更新

`PATCH` 和 `PUT` 的行为相同：发送你想修改的字段。

```bash
curl -X PATCH "https://scheduler.hola.cloud/schedulers/emails" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"display_name": "Transactional emails"}'
```

只能修改 `display_name` 和 `description`；空字符串会清空它们。id 不能重命名。

## 健康状态

```bash
curl "https://scheduler.hola.cloud/schedulers/emails/health" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"status": "ok", "ready": true, "scheduled": 3, "inflight": 1, "scheduler_id": "emails"}
```

## 删除

```bash
curl -X DELETE "https://scheduler.hola.cloud/schedulers/emails" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应 `204 No Content`。该 scheduler 及其所有任务（已调度的和进行中的）都会被丢弃。删除 `default` 会返回 `400 validation_error`。
